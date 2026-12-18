package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"lab10/internal/kdf"
)

// ---------- пользователи ----------

type User struct {
	Name string
	Role string
	salt []byte
	hash []byte
}

const pwIter = 100_000

func newUser(name, role, password string) *User {
	salt := []byte(randomToken(16))
	return &User{Name: name, Role: role, salt: salt, hash: kdf.PBKDF2SHA256([]byte(password), salt, pwIter, 32)}
}

func (u *User) check(password string) bool {
	return subtle.ConstantTimeCompare(u.hash, kdf.PBKDF2SHA256([]byte(password), u.salt, pwIter, 32)) == 1
}

type Note struct {
	ID    int    `json:"id"`
	Owner string `json:"owner"`
	Text  string `json:"text"`
}

// ---------- сервер ----------

type Server struct {
	jwt      *JWT
	sessions *SessionStore
	users    map[string]*User
	dummy    *User // для выравнивания времени ответа при неизвестном логине
	secure   bool  // флаг Secure для cookie (включать при HTTPS)

	mu     sync.Mutex
	notes  []Note
	nextID int
}

func NewServer(secret []byte, secureCookie bool) *Server {
	s := &Server{
		jwt:      NewJWT(secret),
		sessions: NewSessionStore(30 * time.Minute),
		users:    map[string]*User{},
		secure:   secureCookie,
		nextID:   1,
		dummy:    newUser("-", "user", "-"),
	}
	// Демо-пользователи (в реальном проекте — БД).
	for _, u := range []*User{newUser("admin", "admin", "admin123"), newUser("alice", "user", "alice123")} {
		s.users[u.Name] = u
	}
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// --- Задание 5: JWT ---
	mux.HandleFunc("GET /api/public", s.handlePublic)
	mux.HandleFunc("POST /api/login", s.handleJWTLogin)
	mux.Handle("GET /api/profile", chain(http.HandlerFunc(s.handleProfile), s.jwtAuth))
	mux.Handle("GET /api/admin/users", chain(http.HandlerFunc(s.handleAdminUsers), s.jwtAuth, requireRole("admin")))

	// --- Задание 6: сессии + CSRF ---
	mux.Handle("POST /session/login", chain(http.HandlerFunc(s.handleSessionLogin), originCheck))
	mux.Handle("GET /session/me", chain(http.HandlerFunc(s.handleMe), s.sessionAuth))
	mux.Handle("POST /session/logout", chain(http.HandlerFunc(s.handleLogout), originCheck, s.sessionAuth, csrfProtect))
	mux.Handle("GET /session/notes", chain(http.HandlerFunc(s.handleListNotes), s.sessionAuth))
	mux.Handle("POST /session/notes", chain(http.HandlerFunc(s.handleCreateNote), originCheck, s.sessionAuth, csrfProtect))
	mux.Handle("DELETE /session/notes/{id}", chain(http.HandlerFunc(s.handleDeleteNote), originCheck, s.sessionAuth, csrfProtect))

	return securityHeaders(mux)
}

// ---------- вспомогательные функции ----------

type middleware func(http.Handler) http.Handler

// chain оборачивает h в middleware так, что mws[0] выполняется первым.
func chain(h http.Handler, mws ...middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "некорректный JSON")
		return false
	}
	return true
}

type ctxKey int

const (
	claimsKey ctxKey = iota
	sessionKey
)

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY") // защита от clickjacking
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// authenticate проверяет логин/пароль, не раскрывая, что именно неверно.
func (s *Server) authenticate(name, pass string) *User {
	u, ok := s.users[name]
	if !ok {
		s.dummy.check(pass) // та же работа, чтобы нельзя было перебирать логины по времени
		return nil
	}
	if !u.check(pass) {
		return nil
	}
	return u
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// =====================================================================
//  ЗАДАНИЕ 5. JWT
// =====================================================================

func (s *Server) handlePublic(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"message": "публичный ресурс, токен не нужен"})
}

func (s *Server) handleJWTLogin(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	u := s.authenticate(c.Username, c.Password)
	if u == nil {
		writeErr(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	tok, err := s.jwt.Issue(u.Name, u.Role, 15*time.Minute)
	if err != nil {
		writeErr(w, 500, "не удалось выпустить токен")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok, "token_type": "Bearer", "expires_in": 900})
}

// jwtAuth: требует заголовок "Authorization: Bearer <token>".
func (s *Server) jwtAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || tok == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
			writeErr(w, http.StatusUnauthorized, "нужен заголовок Authorization: Bearer <token>")
			return
		}
		claims, err := s.jwt.Parse(tok)
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
			writeErr(w, http.StatusUnauthorized, err.Error())
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey, claims)))
	})
}

// requireRole: пропускает только перечисленные роли (иначе 403).
// Должна стоять ПОСЛЕ jwtAuth.
func requireRole(roles ...string) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, _ := r.Context().Value(claimsKey).(*Claims)
			if c == nil {
				writeErr(w, http.StatusUnauthorized, "не аутентифицирован")
				return
			}
			for _, role := range roles {
				if c.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeErr(w, http.StatusForbidden, "недостаточно прав: нужна роль "+strings.Join(roles, "/"))
		})
	}
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	c := r.Context().Value(claimsKey).(*Claims)
	writeJSON(w, 200, map[string]any{"username": c.Sub, "role": c.Role, "expires": time.Unix(c.Exp, 0).UTC()})
}

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	list := []map[string]string{}
	for _, u := range s.users {
		list = append(list, map[string]string{"username": u.Name, "role": u.Role})
	}
	writeJSON(w, 200, list)
}

// =====================================================================
//  ЗАДАНИЕ 6. Сессии и CSRF
// =====================================================================

const cookieName = "sid"

func (s *Server) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,                    // JS не прочитает cookie → XSS не украдёт сессию
		Secure:   s.secure,                // только по HTTPS
		SameSite: http.SameSiteStrictMode, // браузер не пришлёт cookie с чужого сайта
	}
}

func (s *Server) handleSessionLogin(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	u := s.authenticate(c.Username, c.Password)
	if u == nil {
		writeErr(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	// Если у клиента уже была сессия — уничтожаем: новая сессия получает новый ID.
	if old, err := r.Cookie(cookieName); err == nil {
		s.sessions.Delete(old.Value)
	}
	sess := s.sessions.Create(u.Name, u.Role)
	http.SetCookie(w, s.cookie(sess.ID, int(s.sessions.ttl.Seconds())))
	writeJSON(w, 200, map[string]any{"username": u.Name, "role": u.Role, "csrf_token": sess.CSRF})
}

func (s *Server) sessionAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ck, err := r.Cookie(cookieName)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "нет сессии: выполните вход")
			return
		}
		sess, ok := s.sessions.Get(ck.Value)
		if !ok {
			writeErr(w, http.StatusUnauthorized, "сессия недействительна или истекла")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey, sess)))
	})
}

// csrfProtect (паттерн Synchronizer Token): для небезопасных методов требуем
// заголовок X-CSRF-Token, равный токену из серверной сессии. Чужой сайт может
// заставить браузер отправить cookie, но не может ни узнать токен, ни добавить
// свой заголовок (запрещено политикой same-origin / CORS).
func csrfProtect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		sess, _ := r.Context().Value(sessionKey).(*Session)
		got := r.Header.Get("X-CSRF-Token")
		if sess == nil || got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(sess.CSRF)) != 1 {
			writeErr(w, http.StatusForbidden, "CSRF-токен отсутствует или неверен")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// originCheck — дополнительный слой: если браузер прислал Origin и он не совпадает
// с хостом сервера — запрос кросс-сайтовый и отклоняется.
func originCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" {
			u, err := url.Parse(o)
			if err != nil || u.Host != r.Host {
				writeErr(w, http.StatusForbidden, "кросс-сайтовый запрос отклонён (Origin)")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func sessionOf(r *http.Request) *Session { return r.Context().Value(sessionKey).(*Session) }

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	sess := sessionOf(r)
	writeJSON(w, 200, map[string]any{"username": sess.User, "role": sess.Role, "csrf_token": sess.CSRF})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.sessions.Delete(sessionOf(r).ID)
	http.SetCookie(w, s.cookie("", -1))
	writeJSON(w, 200, map[string]string{"message": "выход выполнен"})
}

func (s *Server) handleListNotes(w http.ResponseWriter, r *http.Request) {
	sess := sessionOf(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Note{}
	for _, n := range s.notes {
		if n.Owner == sess.User || sess.Role == "admin" {
			out = append(out, n)
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	sess := sessionOf(r)
	var in struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Text) == "" || len(in.Text) > 1000 {
		writeErr(w, 400, "text: от 1 до 1000 символов")
		return
	}
	s.mu.Lock()
	n := Note{ID: s.nextID, Owner: sess.User, Text: in.Text}
	s.nextID++
	s.notes = append(s.notes, n)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, n)
}

func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	sess := sessionOf(r)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeErr(w, 400, "id должен быть числом")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, n := range s.notes {
		if n.ID != id {
			continue
		}
		if n.Owner != sess.User && sess.Role != "admin" {
			writeErr(w, http.StatusForbidden, "чужую заметку удалять нельзя")
			return
		}
		s.notes = append(s.notes[:i], s.notes[i+1:]...)
		writeJSON(w, 200, map[string]string{"message": "удалено"})
		return
	}
	writeErr(w, http.StatusNotFound, "заметка не найдена")
}
