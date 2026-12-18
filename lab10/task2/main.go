// Задание 2. Симметричное шифрование AES-256-GCM.
//
//	go run ./task2 encrypt -key "пароль" "секретный текст"
//	go run ./task2 decrypt -key "пароль" "<base64 из encrypt>"
//	go run ./task2 demo
//
// Формат выходных данных: base64( salt[16] | nonce[12] | ciphertext+tag ).
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"os"

	"lab10/internal/kdf"
)

const (
	saltLen = 16
	iter    = 200_000
	keyLen  = 32 // AES-256
)

// Encrypt шифрует plaintext ключом, выведенным из пароля.
func Encrypt(password, plaintext string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	gcm, err := newGCM(password, salt)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := append(salt, nonce...)
	out = gcm.Seal(out, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Decrypt расшифровывает строку из Encrypt. При неверном ключе или
// изменённых данных GCM вернёт ошибку аутентификации.
func Decrypt(password, encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("некорректный base64: %w", err)
	}
	if len(raw) < saltLen+12+16 {
		return "", errors.New("слишком короткие данные")
	}
	salt, rest := raw[:saltLen], raw[saltLen:]
	gcm, err := newGCM(password, salt)
	if err != nil {
		return "", err
	}
	nonce, ct := rest[:gcm.NonceSize()], rest[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", errors.New("неверный ключ или данные повреждены")
	}
	return string(pt), nil
}

func newGCM(password string, salt []byte) (cipher.AEAD, error) {
	key := kdf.PBKDF2SHA256([]byte(password), salt, iter, keyLen)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("использование: task2 encrypt|decrypt|demo -key КЛЮЧ данные")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	key := fs.String("key", "", "секретный ключ (пароль)")
	fs.Parse(os.Args[2:])
	args := fs.Args()

	switch cmd {
	case "encrypt", "decrypt":
		if *key == "" || len(args) < 1 {
			fmt.Fprintln(os.Stderr, "нужны -key и строка")
			os.Exit(2)
		}
		f := Encrypt
		if cmd == "decrypt" {
			f = Decrypt
		}
		res, err := f(*key, args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "ошибка:", err)
			os.Exit(1)
		}
		fmt.Println(res)
	case "demo":
		ct, _ := Encrypt("correct horse", "Привет, AES!")
		fmt.Println("шифртекст:       ", ct)
		pt, _ := Decrypt("correct horse", ct)
		fmt.Println("верный ключ:     ", pt)
		_, err := Decrypt("wrong key", ct)
		fmt.Println("неверный ключ:   ", err)
		ct2, _ := Encrypt("correct horse", "Привет, AES!")
		fmt.Println("тот же текст ещё раз даёт другой шифртекст:", ct != ct2)
	default:
		fmt.Fprintln(os.Stderr, "неизвестная команда", cmd)
		os.Exit(2)
	}
}
