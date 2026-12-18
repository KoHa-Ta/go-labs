package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- in-memory реализация UserStore для тестов ----------

type memStore struct {
	mu     sync.Mutex
	nextID int64
	users  map[int64]User
}

func newMemStore() *memStore { return &memStore{nextID: 1, users: map[int64]User{}} }

func (m *memStore) emailTaken(email string, exceptID int64) bool {
	for _, u := range m.users {
		if u.Email == email && u.ID != exceptID {
			return true
		}
	}
	return false
}

func (m *memStore) List(_ context.Context, p ListParams) ([]User, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []User
	for _, u := range m.users {
		if p.Name != "" && !strings.Contains(strings.ToLower(u.Name), strings.ToLower(p.Name)) {
			continue
		}
		if p.MinAge != nil && u.Age < *p.MinAge {
			continue
		}
		if p.MaxAge != nil && u.Age > *p.MaxAge {
			continue
		}
		all = append(all, u)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	total := len(all)
	from := min(p.Offset(), total)
	to := min(from+p.Limit, total)
	return all[from:to], total, nil
}

func (m *memStore) Get(_ context.Context, id int64) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (m *memStore) Create(_ context.Context, in UserInput) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.emailTaken(in.Email, 0) {
		return User{}, ErrEmailTaken
	}
	u := User{ID: m.nextID, Name: in.Name, Email: in.Email, Age: in.Age, CreatedAt: time.Now()}
	m.users[u.ID] = u
	m.nextID++
	return u, nil
}

func (m *memStore) Update(_ context.Context, id int64, in UserInput) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	if m.emailTaken(in.Email, id) {
		return User{}, ErrEmailTaken
	}
	u.Name, u.Email, u.Age = in.Name, in.Email, in.Age
	m.users[id] = u
	return u, nil
}

func (m *memStore) Delete(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[id]; !ok {
		return ErrNotFound
	}
	delete(m.users, id)
	return nil
}

// brokenStore всегда возвращает внутреннюю ошибку.
type brokenStore struct{}

var errDB = errors.New("connection refused: secret-db-host:5432")

func (brokenStore) List(context.Context, ListParams) ([]User, int, error) { return nil, 0, errDB }
func (brokenStore) Get(context.Context, int64) (User, error)              { return User{}, errDB }
func (brokenStore) Create(context.Context, UserInput) (User, error)       { return User{}, errDB }
func (brokenStore) Update(context.Context, int64, UserInput) (User, error) {
	return User{}, errDB
}
func (brokenStore) Delete(context.Context, int64) error { return errDB }

// ---------- вспомогательные функции ----------

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("bad JSON %q: %v", rec.Body.String(), err)
	}
	return v
}

func seed(t *testing.T, s UserStore) {
	t.Helper()
	for _, in := range []UserInput{
		{"Alice Smith", "alice@example.com", 25},
		{"Bob Brown", "bob@example.com", 30},
		{"Alicia Keys", "alicia@example.com", 41},
		{"Charlie", "charlie@example.com", 17},
		{"Dana Alison", "dana@example.com", 60},
	} {
		if _, err := s.Create(context.Background(), in); err != nil {
			t.Fatal(err)
		}
	}
}

// ---------- POST /users ----------

func TestCreateUser(t *testing.T) {
	store := newMemStore()
	h := NewRouter(store)
	seed(t, store) // id 1..5, занят alice@example.com

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantField  string // поле, которое должно быть в fields ошибки
		wantCode   string
	}{
		{"valid", `{"name":"Eve Adams","email":"eve@example.com","age":28}`, 201, "", ""},
		{"email normalized", `{"name":"  Frank  ","email":" FRANK@Example.COM ","age":33}`, 201, "", ""},
		{"empty name", `{"name":"","email":"x@example.com","age":20}`, 422, "name", "validation_error"},
		{"short name", `{"name":"A","email":"x@example.com","age":20}`, 422, "name", "validation_error"},
		{"bad email", `{"name":"Gina","email":"not-an-email","age":20}`, 422, "email", "validation_error"},
		{"age zero", `{"name":"Gina","email":"g@example.com","age":0}`, 422, "age", "validation_error"},
		{"age too big", `{"name":"Gina","email":"g@example.com","age":200}`, 422, "age", "validation_error"},
		{"negative age", `{"name":"Gina","email":"g@example.com","age":-5}`, 422, "age", "validation_error"},
		{"many errors", `{}`, 422, "email", "validation_error"},
		{"duplicate email", `{"name":"Alice Two","email":"ALICE@example.com","age":22}`, 409, "", "email_taken"},
		{"broken json", `{"name":`, 400, "", "invalid_json"},
		{"unknown field", `{"name":"Hank","email":"h@example.com","age":20,"admin":true}`, 400, "", "invalid_json"},
		{"wrong type", `{"name":"Hank","email":"h@example.com","age":"old"}`, 400, "", "invalid_json"},
		{"two objects", `{"name":"Hank","email":"h@example.com","age":20}{}`, 400, "", "invalid_json"},
		{"empty body", ``, 400, "", "invalid_json"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "POST", "/users", tc.body)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.wantStatus == 201 {
				u := decode[User](t, rec)
				if u.ID == 0 || rec.Header().Get("Location") == "" {
					t.Errorf("expected id and Location header, got %+v / %q", u, rec.Header().Get("Location"))
				}
				if u.Email != strings.ToLower(u.Email) || u.Name != strings.TrimSpace(u.Name) {
					t.Errorf("input not normalized: %+v", u)
				}
				return
			}
			er := decode[errorResponse](t, rec)
			if er.Error.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", er.Error.Code, tc.wantCode)
			}
			if tc.wantField != "" {
				if _, ok := er.Error.Fields[tc.wantField]; !ok {
					t.Errorf("fields %v missing %q", er.Error.Fields, tc.wantField)
				}
			}
		})
	}
}

// ---------- GET /users/{id} ----------

func TestGetUser(t *testing.T) {
	store := newMemStore()
	h := NewRouter(store)
	seed(t, store)

	t.Run("found", func(t *testing.T) {
		rec := do(t, h, "GET", "/users/2", "")
		if rec.Code != 200 {
			t.Fatalf("status = %d", rec.Code)
		}
		if u := decode[User](t, rec); u.ID != 2 || u.Name != "Bob Brown" {
			t.Errorf("got %+v", u)
		}
	})
	for name, tc := range map[string]struct {
		path   string
		status int
		code   string
	}{
		"not found": {"/users/999", 404, "not_found"},
		"letters":   {"/users/abc", 400, "invalid_id"},
		"zero":      {"/users/0", 400, "invalid_id"},
		"negative":  {"/users/-1", 400, "invalid_id"},
		"overflow":  {"/users/99999999999999999999", 400, "invalid_id"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := do(t, h, "GET", tc.path, "")
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if er := decode[errorResponse](t, rec); er.Error.Code != tc.code {
				t.Errorf("code = %q, want %q", er.Error.Code, tc.code)
			}
		})
	}
}

// ---------- GET /users (пагинация и фильтры) ----------

func TestListUsers(t *testing.T) {
	store := newMemStore()
	h := NewRouter(store)

	t.Run("empty list is [] not null", func(t *testing.T) {
		rec := do(t, h, "GET", "/users", "")
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"data":[]`) {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
	})

	seed(t, store)

	tests := []struct {
		name      string
		query     string
		wantIDs   []int64
		wantTotal int
		wantPages int
	}{
		{"defaults", "", []int64{1, 2, 3, 4, 5}, 5, 1},
		{"first page", "?limit=2", []int64{1, 2}, 5, 3},
		{"second page", "?limit=2&page=2", []int64{3, 4}, 5, 3},
		{"last partial page", "?limit=2&page=3", []int64{5}, 5, 3},
		{"page out of range", "?limit=2&page=10", []int64{}, 5, 3},
		{"name filter ci", "?name=ALIC", []int64{1, 3}, 2, 1},
		{"name no match", "?name=zzz", []int64{}, 0, 0},
		{"min_age", "?min_age=30", []int64{2, 3, 5}, 3, 1},
		{"max_age", "?max_age=25", []int64{1, 4}, 2, 1},
		{"age range", "?min_age=25&max_age=41", []int64{1, 2, 3}, 3, 1},
		{"combined + paging", "?name=ali&min_age=20&limit=1&page=2", []int64{3}, 3, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "GET", "/users"+tc.query, "")
			if rec.Code != 200 {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}
			resp := decode[listResponse](t, rec)
			ids := []int64{}
			for _, u := range resp.Data {
				ids = append(ids, u.ID)
			}
			if len(ids) != len(tc.wantIDs) {
				t.Fatalf("ids = %v, want %v", ids, tc.wantIDs)
			}
			for i := range ids {
				if ids[i] != tc.wantIDs[i] {
					t.Fatalf("ids = %v, want %v", ids, tc.wantIDs)
				}
			}
			if resp.Meta.Total != tc.wantTotal || resp.Meta.TotalPages != tc.wantPages {
				t.Errorf("meta = %+v, want total=%d pages=%d", resp.Meta, tc.wantTotal, tc.wantPages)
			}
		})
	}

	for name, q := range map[string]string{
		"page zero":       "?page=0",
		"page text":       "?page=abc",
		"limit too big":   "?limit=1000",
		"limit zero":      "?limit=0",
		"min_age text":    "?min_age=x",
		"age above max":   "?max_age=500",
		"min greater max": "?min_age=50&max_age=10",
	} {
		t.Run("invalid/"+name, func(t *testing.T) {
			rec := do(t, h, "GET", "/users"+q, "")
			if rec.Code != 422 {
				t.Fatalf("status = %d, want 422; body=%s", rec.Code, rec.Body)
			}
		})
	}
}

// ---------- PUT /users/{id} ----------

func TestUpdateUser(t *testing.T) {
	store := newMemStore()
	h := NewRouter(store)
	seed(t, store)

	valid := `{"name":"Robert Brown","email":"robert@example.com","age":31}`

	t.Run("ok", func(t *testing.T) {
		rec := do(t, h, "PUT", "/users/2", valid)
		if rec.Code != 200 {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body)
		}
		if u := decode[User](t, rec); u.Name != "Robert Brown" || u.Age != 31 || u.ID != 2 {
			t.Errorf("got %+v", u)
		}
		if got := decode[User](t, do(t, h, "GET", "/users/2", "")); got.Email != "robert@example.com" {
			t.Errorf("update not persisted: %+v", got)
		}
	})
	t.Run("same email for same user is allowed", func(t *testing.T) {
		rec := do(t, h, "PUT", "/users/1", `{"name":"Alice S.","email":"alice@example.com","age":26}`)
		if rec.Code != 200 {
			t.Fatalf("status = %d: %s", rec.Code, rec.Body)
		}
	})
	cases := []struct {
		name, path, body string
		status           int
	}{
		{"not found", "/users/999", valid, 404},
		{"bad id", "/users/abc", valid, 400},
		{"invalid data", "/users/2", `{"name":"R","email":"bad","age":0}`, 422},
		{"email of another user", "/users/2", `{"name":"Robert","email":"alice@example.com","age":31}`, 409},
		{"broken json", "/users/2", `{`, 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if rec := do(t, h, "PUT", tc.path, tc.body); rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.status, rec.Body)
			}
		})
	}
}

// ---------- DELETE /users/{id} ----------

func TestDeleteUser(t *testing.T) {
	store := newMemStore()
	h := NewRouter(store)
	seed(t, store)

	t.Run("ok", func(t *testing.T) {
		rec := do(t, h, "DELETE", "/users/3", "")
		if rec.Code != 204 || rec.Body.Len() != 0 {
			t.Fatalf("status = %d body=%q", rec.Code, rec.Body)
		}
		if rec := do(t, h, "GET", "/users/3", ""); rec.Code != 404 {
			t.Errorf("user still exists, status = %d", rec.Code)
		}
	})
	t.Run("second delete is 404", func(t *testing.T) {
		if rec := do(t, h, "DELETE", "/users/3", ""); rec.Code != 404 {
			t.Fatalf("status = %d", rec.Code)
		}
	})
	t.Run("bad id", func(t *testing.T) {
		if rec := do(t, h, "DELETE", "/users/xyz", ""); rec.Code != 400 {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

// ---------- централизованная обработка ошибок ----------

func TestInternalErrorsAreHidden(t *testing.T) {
	h := NewRouter(brokenStore{})
	valid := `{"name":"Alice","email":"a@example.com","age":20}`

	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/users", ""},
		{"GET", "/users/1", ""},
		{"POST", "/users", valid},
		{"PUT", "/users/1", valid},
		{"DELETE", "/users/1", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := do(t, h, tc.method, tc.path, tc.body)
			if rec.Code != 500 {
				t.Fatalf("status = %d, want 500", rec.Code)
			}
			if strings.Contains(rec.Body.String(), "secret-db-host") {
				t.Errorf("internal error details leaked: %s", rec.Body)
			}
			if er := decode[errorResponse](t, rec); er.Error.Code != "internal_error" {
				t.Errorf("code = %q", er.Error.Code)
			}
		})
	}
}

func TestPanicRecovery(t *testing.T) {
	h := recoverMW(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := do(t, h, "GET", "/", "")
	if rec.Code != 500 {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := NewRouter(newMemStore())
	if rec := do(t, h, "PATCH", "/users/1", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
}
