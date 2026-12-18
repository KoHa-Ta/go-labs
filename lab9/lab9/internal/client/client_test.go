package client_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"lab9/internal/client"
	"lab9/internal/server"
)

// newEnv поднимает настоящий сервер на случайном порту.
func newEnv(t *testing.T) string {
	t.Helper()
	ts := httptest.NewServer(server.New().Handler())
	t.Cleanup(ts.Close)
	return ts.URL
}

// loggedIn создаёт клиента, регистрирует и авторизует его.
func loggedIn(t *testing.T, url, login string) *client.Client {
	t.Helper()
	c := client.New(url)
	if err := c.Register(login, "secret"); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := c.Login(login, "secret"); err != nil {
		t.Fatalf("login: %v", err)
	}
	return c
}

func wantStatus(t *testing.T, err error, status int) {
	t.Helper()
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != status {
		t.Fatalf("ожидалась ошибка HTTP %d, получено: %v", status, err)
	}
}

func TestAuth(t *testing.T) {
	url := newEnv(t)
	c := client.New(url)

	// без токена клиент даже не отправляет защищённый запрос
	if _, err := c.List(); !errors.Is(err, client.ErrNotLoggedIn) {
		t.Fatalf("ожидалась ErrNotLoggedIn, получено %v", err)
	}
	// регистрация и повторная регистрация
	if err := c.Register("alice", "secret"); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, c.Register("alice", "other"), http.StatusConflict)
	wantStatus(t, c.Register("x", "1"), http.StatusBadRequest)
	// неверный пароль
	wantStatus(t, c.Login("alice", "wrong"), http.StatusUnauthorized)
	wantStatus(t, c.Login("nobody", "secret"), http.StatusUnauthorized)
	if c.LoggedIn() {
		t.Fatal("токен не должен сохраниться после неудачного входа")
	}
	// успешный вход сохраняет токен
	if err := c.Login("alice", "secret"); err != nil || !c.LoggedIn() {
		t.Fatalf("вход не удался: %v", err)
	}
	// после выхода токен забыт, а старый токен на сервере недействителен
	old := c.Token()
	if err := c.Logout(); err != nil || c.LoggedIn() {
		t.Fatalf("выход не удался: %v", err)
	}
	req, _ := http.NewRequest("GET", url+"/users", nil)
	req.Header.Set("Authorization", "Bearer "+old)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("старый токен должен быть отклонён, статус %d", resp.StatusCode)
	}
}

func TestCRUD(t *testing.T) {
	c := loggedIn(t, newEnv(t), "bob")

	users, err := c.List()
	if err != nil || len(users) != 0 {
		t.Fatalf("список должен быть пустым: %v %v", users, err)
	}

	// Create
	u, err := c.Create(client.User{Name: "Иван", Email: "ivan@example.com", Age: 30})
	if err != nil || u.ID != 1 {
		t.Fatalf("create: %+v %v", u, err)
	}
	// Read
	got, err := c.Get(u.ID)
	if err != nil || got != u {
		t.Fatalf("get: %+v %v", got, err)
	}
	// Update
	u.Name, u.Age = "Иван Петров", 31
	if _, err := c.Update(u); err != nil {
		t.Fatal(err)
	}
	if got, _ = c.Get(u.ID); got != u {
		t.Fatalf("после обновления: %+v", got)
	}
	// Delete
	if err := c.Delete(u.ID); err != nil {
		t.Fatal(err)
	}
	_, err = c.Get(u.ID)
	wantStatus(t, err, http.StatusNotFound)
}

func TestErrors(t *testing.T) {
	c := loggedIn(t, newEnv(t), "carol")

	_, err := c.Create(client.User{Name: "", Email: "a@b", Age: 1})
	wantStatus(t, err, http.StatusBadRequest)
	_, err = c.Create(client.User{Name: "A", Email: "no-at", Age: 1})
	wantStatus(t, err, http.StatusBadRequest)
	_, err = c.Create(client.User{Name: "A", Email: "a@b", Age: 500})
	wantStatus(t, err, http.StatusBadRequest)
	_, err = c.Get(999)
	wantStatus(t, err, http.StatusNotFound)
	_, err = c.Update(client.User{ID: 999, Name: "A", Email: "a@b", Age: 1})
	wantStatus(t, err, http.StatusNotFound)
	wantStatus(t, c.Delete(999), http.StatusNotFound)
	_, err = c.Get(-5)
	wantStatus(t, err, http.StatusBadRequest)
}

func TestServerUnavailable(t *testing.T) {
	ts := httptest.NewServer(http.NotFoundHandler())
	url := ts.URL
	ts.Close() // сервер выключен

	err := client.New(url).Register("someone", "secret")
	if err == nil || !strings.Contains(err.Error(), "сервер недоступен") {
		t.Fatalf("ожидалась ошибка недоступности: %v", err)
	}
}

func TestFormatting(t *testing.T) {
	var buf bytes.Buffer
	client.PrintUsers(&buf, nil)
	if !strings.Contains(buf.String(), "пуст") {
		t.Fatalf("пустой список: %q", buf.String())
	}
	buf.Reset()
	client.PrintUsers(&buf, []client.User{{ID: 1, Name: "Анна", Email: "a@b.c", Age: 20}})
	for _, want := range []string{"ID", "Анна", "a@b.c", "Всего: 1"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("в выводе нет %q:\n%s", want, buf.String())
		}
	}
}

// Несколько клиентов одновременно работают с одним сервером.
// Запускайте с -race, чтобы проверить отсутствие гонок данных.
func TestManyClientsConcurrently(t *testing.T) {
	url := newEnv(t)
	const clients, perClient = 20, 10

	var wg sync.WaitGroup
	errs := make(chan error, clients)
	for i := 0; i < clients; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := client.New(url)
			login := fmt.Sprintf("user%d", i)
			if err := c.Register(login, "secret"); err != nil {
				errs <- err
				return
			}
			if err := c.Login(login, "secret"); err != nil {
				errs <- err
				return
			}
			for j := 0; j < perClient; j++ {
				u, err := c.Create(client.User{Name: fmt.Sprintf("u%d-%d", i, j), Email: "x@y.z", Age: 20})
				if err != nil {
					errs <- err
					return
				}
				if _, err := c.Get(u.ID); err != nil {
					errs <- err
					return
				}
				if _, err := c.List(); err != nil {
					errs <- err
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	users, err := loggedIn(t, url, "checker").List()
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != clients*perClient {
		t.Fatalf("ожидалось %d пользователей, получено %d", clients*perClient, len(users))
	}
	seen := map[int]bool{}
	for _, u := range users {
		if seen[u.ID] {
			t.Fatalf("повторяющийся ID %d", u.ID)
		}
		seen[u.ID] = true
	}
}
