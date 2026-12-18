package main

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // отказ ГСЧ ОС — безопасно продолжать нельзя
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Session — серверное состояние авторизованного пользователя.
// Браузеру отдаётся только непредсказуемый ID (в cookie).
type Session struct {
	ID      string
	User    string
	Role    string
	CSRF    string // CSRF-токен, привязанный к этой сессии
	Expires time.Time
}

type SessionStore struct {
	mu  sync.Mutex
	m   map[string]*Session
	ttl time.Duration
	now func() time.Time
}

func NewSessionStore(ttl time.Duration) *SessionStore {
	return &SessionStore{m: map[string]*Session{}, ttl: ttl, now: time.Now}
}

// Create всегда создаёт НОВЫЙ id — при каждом входе (защита от session fixation).
func (s *SessionStore) Create(user, role string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gc()
	sess := &Session{ID: randomToken(32), User: user, Role: role, CSRF: randomToken(32), Expires: s.now().Add(s.ttl)}
	s.m[sess.ID] = sess
	return sess
}

// Get возвращает живую сессию и продлевает её (скользящее окно).
func (s *SessionStore) Get(id string) (*Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.m[id]
	if !ok {
		return nil, false
	}
	if !s.now().Before(sess.Expires) {
		delete(s.m, id)
		return nil, false
	}
	sess.Expires = s.now().Add(s.ttl)
	return sess, true
}

func (s *SessionStore) Delete(id string) {
	s.mu.Lock()
	delete(s.m, id)
	s.mu.Unlock()
}

// gc удаляет просроченные сессии (вызывать под локом).
func (s *SessionStore) gc() {
	now := s.now()
	for id, v := range s.m {
		if !now.Before(v.Expires) {
			delete(s.m, id)
		}
	}
}
