package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Claims — полезная нагрузка токена.
type Claims struct {
	Sub  string `json:"sub"`  // имя пользователя
	Role string `json:"role"` // admin | user
	Iat  int64  `json:"iat"`  // время выпуска
	Exp  int64  `json:"exp"`  // время истечения
}

// JWT — минимальная реализация JWT HS256 (RFC 7519) на стандартной библиотеке.
type JWT struct {
	secret []byte
	now    func() time.Time // подменяется в тестах
}

func NewJWT(secret []byte) *JWT { return &JWT{secret: secret, now: time.Now} }

var b64 = base64.RawURLEncoding

const headerB64 = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9" // {"alg":"HS256","typ":"JWT"}

func (j *JWT) sign(data string) string {
	m := hmac.New(sha256.New, j.secret)
	m.Write([]byte(data))
	return b64.EncodeToString(m.Sum(nil))
}

// Issue выпускает подписанный токен.
func (j *JWT) Issue(sub, role string, ttl time.Duration) (string, error) {
	now := j.now()
	payload, err := json.Marshal(Claims{Sub: sub, Role: role, Iat: now.Unix(), Exp: now.Add(ttl).Unix()})
	if err != nil {
		return "", err
	}
	unsigned := headerB64 + "." + b64.EncodeToString(payload)
	return unsigned + "." + j.sign(unsigned), nil
}

var ErrInvalidToken = errors.New("invalid token")
var ErrExpiredToken = errors.New("token expired")

// Parse проверяет формат, алгоритм, подпись и срок действия.
func (j *JWT) Parse(token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}
	// 1. Алгоритм берём НЕ из токена, а фиксируем: так закрывается атака "alg":"none"
	//    и подмена алгоритма. Любой заголовок, кроме HS256, — отказ.
	hdr, err := b64.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var h struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(hdr, &h) != nil || h.Alg != "HS256" {
		return nil, ErrInvalidToken
	}
	// 2. Подпись, сравнение в постоянное время.
	got, err := b64.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}
	want, _ := b64.DecodeString(j.sign(parts[0] + "." + parts[1]))
	if !hmac.Equal(got, want) {
		return nil, ErrInvalidToken
	}
	// 3. Только после проверки подписи доверяем содержимому.
	raw, err := b64.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var c Claims
	if json.Unmarshal(raw, &c) != nil || c.Sub == "" {
		return nil, ErrInvalidToken
	}
	if j.now().Unix() >= c.Exp {
		return nil, ErrExpiredToken
	}
	return &c, nil
}
