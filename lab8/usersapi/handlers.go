package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type UserHandler struct{ store UserStore }

// appHandler — хендлер, возвращающий error. Ошибки обрабатываются централизованно в wrap.
type appHandler func(w http.ResponseWriter, r *http.Request) error

func wrap(h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			writeError(w, r, err)
		}
	}
}

// NewRouter собирает маршруты и middleware.
func NewRouter(store UserStore) http.Handler {
	h := &UserHandler{store: store}
	mux := http.NewServeMux()
	mux.Handle("GET /users", wrap(h.List))
	mux.Handle("GET /users/{id}", wrap(h.Get))
	mux.Handle("POST /users", wrap(h.Create))
	mux.Handle("PUT /users/{id}", wrap(h.Update))
	mux.Handle("DELETE /users/{id}", wrap(h.Delete))
	return recoverMW(loggingMW(mux))
}

// ---------- middleware ----------

func recoverMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeError(w, r, fmt.Errorf("panic: %v", rec))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func loggingMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.RequestURI(), sw.status, time.Since(start))
	})
}

// ---------- helpers ----------

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, badRequest("invalid_id", "id must be a positive integer")
	}
	return id, nil
}

func decodeInput(w http.ResponseWriter, r *http.Request) (UserInput, error) {
	var in UserInput
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&in); err != nil {
		return in, badRequest("invalid_json", "request body must be valid JSON with known fields: "+err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return in, badRequest("invalid_json", "request body must contain a single JSON object")
	}

	in.Normalize()
	if verr := in.Validate(); verr != nil {
		return in, verr
	}
	return in, nil
}

// ---------- handlers ----------

type listMeta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type listResponse struct {
	Data []User   `json:"data"`
	Meta listMeta `json:"meta"`
}

func parseListParams(r *http.Request) (ListParams, error) {
	q := r.URL.Query()
	p := ListParams{Name: strings.TrimSpace(q.Get("name")), Page: 1, Limit: 10}
	bad := map[string]string{}

	intParam := func(key string, min, max int) (int, bool) {
		v := q.Get(key)
		if v == "" {
			return 0, false
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < min || n > max {
			bad[key] = fmt.Sprintf("must be an integer between %d and %d", min, max)
			return 0, false
		}
		return n, true
	}

	if n, ok := intParam("page", 1, 1<<30); ok {
		p.Page = n
	}
	if n, ok := intParam("limit", 1, 100); ok {
		p.Limit = n
	}
	if n, ok := intParam("min_age", 0, maxAge); ok {
		p.MinAge = &n
	}
	if n, ok := intParam("max_age", 0, maxAge); ok {
		p.MaxAge = &n
	}
	if p.MinAge != nil && p.MaxAge != nil && *p.MinAge > *p.MaxAge {
		bad["min_age"] = "must not be greater than max_age"
	}

	if len(bad) > 0 {
		return p, &ValidationError{Fields: bad}
	}
	return p, nil
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) error {
	p, err := parseListParams(r)
	if err != nil {
		return err
	}
	users, total, err := h.store.List(r.Context(), p)
	if err != nil {
		return err
	}
	if users == nil {
		users = []User{}
	}
	pages := (total + p.Limit - 1) / p.Limit
	writeJSON(w, http.StatusOK, listResponse{
		Data: users,
		Meta: listMeta{Page: p.Page, Limit: p.Limit, Total: total, TotalPages: pages},
	})
	return nil
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	u, err := h.store.Get(r.Context(), id)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, u)
	return nil
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) error {
	in, err := decodeInput(w, r)
	if err != nil {
		return err
	}
	u, err := h.store.Create(r.Context(), in)
	if err != nil {
		return err
	}
	w.Header().Set("Location", "/users/"+strconv.FormatInt(u.ID, 10))
	writeJSON(w, http.StatusCreated, u)
	return nil
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	in, err := decodeInput(w, r)
	if err != nil {
		return err
	}
	u, err := h.store.Update(r.Context(), id, in)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, u)
	return nil
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	if err := h.store.Delete(r.Context(), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
