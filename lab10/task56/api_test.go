package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func newTestServer(t *testing.T) (*Server, *httptest.Server) {
	s := NewServer(secret, false)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return s, ts
}

func do(t *testing.T, c *http.Client, method, url string, body any, hdr map[string]string) (int, map[string]any) {
	t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, url, rd)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func jwtLogin(t *testing.T, base, user, pass string) string {
	code, out := do(t, http.DefaultClient, "POST", base+"/api/login", credentials{user, pass}, nil)
	if code != 200 {
		t.Fatalf("login %s: %d %v", user, code, out)
	}
	return out["token"].(string)
}

func bearer(tok string) map[string]string { return map[string]string{"Authorization": "Bearer " + tok} }

// ---------------- Задание 5 ----------------

func TestJWT(t *testing.T) {
	s, ts := newTestServer(t)
	c := http.DefaultClient
	userTok := jwtLogin(t, ts.URL, "alice", "alice123")
	adminTok := jwtLogin(t, ts.URL, "admin", "admin123")

	// токен для подмены: подпись от user, а payload от admin
	parts := strings.Split(userTok, ".")
	forgedPayload := b64.EncodeToString([]byte(`{"sub":"alice","role":"admin","iat":1,"exp":99999999999}`))
	forged := parts[0] + "." + forgedPayload + "." + parts[2]
	// alg=none
	none := b64.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + forgedPayload + "."
	// просроченный
	past := NewJWT(secret)
	past.now = func() time.Time { return time.Now().Add(-time.Hour) }
	expired, _ := past.Issue("alice", "user", time.Minute)
	// подписан чужим секретом
	foreign, _ := NewJWT([]byte("another-secret-another-secret-123")).Issue("admin", "admin", time.Hour)
	_ = s

	cases := []struct {
		name, method, path string
		hdr                map[string]string
		want               int
	}{
		{"публичный без токена", "GET", "/api/public", nil, 200},
		{"защищённый без токена", "GET", "/api/profile", nil, 401},
		{"валидный user-токен", "GET", "/api/profile", bearer(userTok), 200},
		{"мусор вместо токена", "GET", "/api/profile", bearer("abc.def.ghi"), 401},
		{"не Bearer-схема", "GET", "/api/profile", map[string]string{"Authorization": "Basic " + userTok}, 401},
		{"подделанный payload (role=admin)", "GET", "/api/admin/users", bearer(forged), 401},
		{"alg=none", "GET", "/api/admin/users", bearer(none), 401},
		{"просроченный токен", "GET", "/api/profile", bearer(expired), 401},
		{"чужой секрет", "GET", "/api/profile", bearer(foreign), 401},
		{"user → admin-маршрут", "GET", "/api/admin/users", bearer(userTok), 403},
		{"admin → admin-маршрут", "GET", "/api/admin/users", bearer(adminTok), 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, out := do(t, c, tc.method, ts.URL+tc.path, nil, tc.hdr)
			if got != tc.want {
				t.Fatalf("ожидали %d, получили %d (%v)", tc.want, got, out)
			}
		})
	}

	t.Run("неверный пароль", func(t *testing.T) {
		code, _ := do(t, c, "POST", ts.URL+"/api/login", credentials{"admin", "wrong"}, nil)
		if code != 401 {
			t.Fatal(code)
		}
	})
	t.Run("неизвестный пользователь", func(t *testing.T) {
		code, _ := do(t, c, "POST", ts.URL+"/api/login", credentials{"nobody", "x"}, nil)
		if code != 401 {
			t.Fatal(code)
		}
	})
}

// ---------------- Задание 6 ----------------

func TestSessionAndCSRF(t *testing.T) {
	_, ts := newTestServer(t)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar} // «браузер» с cookie
	base := ts.URL

	code, _ := do(t, c, "GET", base+"/session/me", nil, nil)
	if code != 401 {
		t.Fatalf("без входа ожидали 401, получили %d", code)
	}

	code, out := do(t, c, "POST", base+"/session/login", credentials{"alice", "alice123"}, nil)
	if code != 200 {
		t.Fatalf("login: %d %v", code, out)
	}
	csrf := out["csrf_token"].(string)

	sid1 := ""
	for _, ck := range jar.Cookies(mustURL(base)) {
		if ck.Name == "sid" {
			sid1 = ck.Value
		}
	}
	if sid1 == "" {
		t.Fatal("cookie sid не установлена")
	}

	t.Run("cookie HttpOnly+SameSite", func(t *testing.T) {
		req, _ := http.NewRequest("POST", base+"/session/login", strings.NewReader(`{"username":"alice","password":"alice123"}`))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		ck := resp.Cookies()[0]
		if !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode {
			t.Fatalf("флаги cookie: %+v", ck)
		}
	})

	t.Run("GET работает без CSRF-токена", func(t *testing.T) {
		code, _ := do(t, c, "GET", base+"/session/me", nil, nil)
		if code != 200 {
			t.Fatal(code)
		}
	})
	t.Run("POST без CSRF-токена → 403 (атака)", func(t *testing.T) {
		code, _ := do(t, c, "POST", base+"/session/notes", map[string]string{"text": "x"}, nil)
		if code != 403 {
			t.Fatal(code)
		}
	})
	t.Run("POST с неверным CSRF-токеном → 403", func(t *testing.T) {
		code, _ := do(t, c, "POST", base+"/session/notes", map[string]string{"text": "x"}, map[string]string{"X-CSRF-Token": "forged"})
		if code != 403 {
			t.Fatal(code)
		}
	})
	t.Run("POST с чужим Origin → 403", func(t *testing.T) {
		code, _ := do(t, c, "POST", base+"/session/notes", map[string]string{"text": "x"},
			map[string]string{"X-CSRF-Token": csrf, "Origin": "https://evil.example"})
		if code != 403 {
			t.Fatal(code)
		}
	})
	var noteID float64
	t.Run("POST с верным токеном → 201", func(t *testing.T) {
		code, out := do(t, c, "POST", base+"/session/notes", map[string]string{"text": "моя заметка"}, map[string]string{"X-CSRF-Token": csrf})
		if code != 201 {
			t.Fatal(code, out)
		}
		noteID = out["id"].(float64)
	})
	t.Run("DELETE без токена → 403, с токеном → 200", func(t *testing.T) {
		u := base + "/session/notes/1"
		if code, _ := do(t, c, "DELETE", u, nil, nil); code != 403 {
			t.Fatal(code)
		}
		if code, _ := do(t, c, "DELETE", u, nil, map[string]string{"X-CSRF-Token": csrf}); code != 200 {
			t.Fatal(code, noteID)
		}
	})
	t.Run("повторный вход меняет ID сессии (fixation)", func(t *testing.T) {
		do(t, c, "POST", base+"/session/login", credentials{"alice", "alice123"}, nil)
		var sid2 string
		for _, ck := range jar.Cookies(mustURL(base)) {
			if ck.Name == "sid" {
				sid2 = ck.Value
			}
		}
		if sid2 == "" || sid2 == sid1 {
			t.Fatal("ID сессии не обновился")
		}
		// старая сессия мертва
		old, _ := cookiejar.New(nil)
		old.SetCookies(mustURL(base), []*http.Cookie{{Name: "sid", Value: sid1}})
		if code, _ := do(t, &http.Client{Jar: old}, "GET", base+"/session/me", nil, nil); code != 401 {
			t.Fatalf("старая сессия ещё жива: %d", code)
		}
	})
	t.Run("logout уничтожает сессию", func(t *testing.T) {
		_, me := do(t, c, "GET", base+"/session/me", nil, nil)
		tok := me["csrf_token"].(string)
		if code, _ := do(t, c, "POST", base+"/session/logout", nil, map[string]string{"X-CSRF-Token": tok}); code != 200 {
			t.Fatal(code)
		}
		if code, _ := do(t, c, "GET", base+"/session/me", nil, nil); code != 401 {
			t.Fatal(code)
		}
	})
}

func TestSessionExpiry(t *testing.T) {
	st := NewSessionStore(time.Minute)
	now := time.Now()
	st.now = func() time.Time { return now }
	s := st.Create("alice", "user")
	if _, ok := st.Get(s.ID); !ok {
		t.Fatal("сессия должна быть жива")
	}
	now = now.Add(2 * time.Minute)
	if _, ok := st.Get(s.ID); ok {
		t.Fatal("сессия должна истечь")
	}
}

func mustURL(s string) *url.URL { u, _ := url.Parse(s); return u }
