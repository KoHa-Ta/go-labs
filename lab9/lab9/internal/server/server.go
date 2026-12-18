// Пакет server — учебный REST-сервер из предыдущих лабораторных работ.
// Хранилище — в памяти, защищено мьютексом, поэтому сервер безопасно
// обслуживает много клиентов одновременно (каждый запрос — своя горутина).
package server

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

type account struct{ salt, hash string }

type Server struct {
	mu       sync.RWMutex
	users    map[int]User
	nextID   int
	accounts map[string]account // логин -> соль и хэш пароля
	tokens   map[string]string  // токен сессии -> логин
}

func New() *Server {
	return &Server{
		users:    make(map[int]User),
		nextID:   1,
		accounts: make(map[string]account),
		tokens:   make(map[string]string),
	}
}

// Handler возвращает маршрутизатор со всеми маршрутами API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	// Открытые маршруты
	mux.HandleFunc("POST /register", s.handleRegister)
	mux.HandleFunc("POST /login", s.handleLogin)
	// Маршруты, требующие токен
	mux.HandleFunc("POST /logout", s.auth(s.handleLogout))
	mux.HandleFunc("GET /users", s.auth(s.handleList))
	mux.HandleFunc("GET /users/{id}", s.auth(s.handleGet))
	mux.HandleFunc("POST /users", s.auth(s.handleCreate))
	mux.HandleFunc("PUT /users/{id}", s.auth(s.handleUpdate))
	mux.HandleFunc("DELETE /users/{id}", s.auth(s.handleDelete))
	return mux
}

// ---------- вспомогательные функции ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeErr(w, http.StatusBadRequest, "некорректный JSON: "+err.Error())
		return false
	}
	return true
}

func validate(u User) string {
	switch {
	case strings.TrimSpace(u.Name) == "":
		return "имя не может быть пустым"
	case !strings.Contains(u.Email, "@"):
		return "email должен содержать символ @"
	case u.Age < 0 || u.Age > 150:
		return "возраст должен быть в диапазоне 0..150"
	}
	return ""
}

func hashPassword(salt, password string) string {
	sum := sha256.Sum256([]byte(salt + password))
	return hex.EncodeToString(sum[:])
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func pathID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

// ---------- авторизация ----------

type credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !decode(w, r, &c) {
		return
	}
	if len(c.Login) < 3 || len(c.Password) < 4 {
		writeErr(w, http.StatusBadRequest, "логин от 3 символов, пароль от 4")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.accounts[c.Login]; exists {
		writeErr(w, http.StatusConflict, "такой логин уже занят")
		return
	}
	salt := randomHex(8)
	s.accounts[c.Login] = account{salt: salt, hash: hashPassword(salt, c.Password)}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "зарегистрирован"})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !decode(w, r, &c) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	acc, ok := s.accounts[c.Login]
	want := hashPassword(acc.salt, c.Password)
	if !ok || subtle.ConstantTimeCompare([]byte(want), []byte(acc.hash)) != 1 {
		writeErr(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	token := randomHex(16)
	s.tokens[token] = c.Login
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func bearer(r *http.Request) string {
	t, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return t
}

// auth — middleware: пропускает запрос, только если в заголовке верный токен.
func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearer(r)
		s.mu.RLock()
		_, ok := s.tokens[token]
		s.mu.RUnlock()
		if token == "" || !ok {
			writeErr(w, http.StatusUnauthorized, "требуется авторизация (заголовок Authorization: Bearer <токен>)")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	delete(s.tokens, bearer(r))
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// ---------- CRUD ----------

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	list := make([]User, 0, len(s.users))
	for _, u := range s.users {
		list = append(list, u)
	}
	s.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}
	s.mu.RLock()
	u, found := s.users[id]
	s.mu.RUnlock()
	if !found {
		writeErr(w, http.StatusNotFound, "пользователь не найден")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var u User
	if !decode(w, r, &u) {
		return
	}
	if msg := validate(u); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	s.mu.Lock()
	u.ID = s.nextID
	s.nextID++
	s.users[u.ID] = u
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}
	var u User
	if !decode(w, r, &u) {
		return
	}
	if msg := validate(u); msg != "" {
		writeErr(w, http.StatusBadRequest, msg)
		return
	}
	u.ID = id
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, found := s.users[id]; !found {
		writeErr(w, http.StatusNotFound, "пользователь не найден")
		return
	}
	s.users[id] = u
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeErr(w, http.StatusBadRequest, "id должен быть положительным числом")
		return
	}
	s.mu.Lock()
	_, found := s.users[id]
	delete(s.users, id)
	s.mu.Unlock()
	if !found {
		writeErr(w, http.StatusNotFound, "пользователь не найден")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
