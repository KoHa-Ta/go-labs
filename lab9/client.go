// Пакет client — HTTP-клиент к REST-серверу.
// Здесь вся работа с сетью: сборка запросов, токен, разбор ответов и ошибок.
// Консольное меню (cmd/client) использует только этот пакет.
package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// APIError — ошибка, которую вернул сервер (статус не 2xx).
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ошибка сервера (HTTP %d): %s", e.Status, e.Message)
}

// ErrNotLoggedIn возвращается, если защищённый метод вызван без токена.
var ErrNotLoggedIn = errors.New("вы не авторизованы: сначала выполните вход")

type Client struct {
	baseURL string
	http    *http.Client

	mu    sync.RWMutex // защищает token, т.к. клиент можно использовать из нескольких горутин
	token string
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) Token() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.token
}

func (c *Client) setToken(t string) {
	c.mu.Lock()
	c.token = t
	c.mu.Unlock()
}

func (c *Client) LoggedIn() bool { return c.Token() != "" }

// do — единая точка отправки запросов.
//   - in  — тело запроса (будет закодировано в JSON), может быть nil;
//   - out — куда разобрать JSON-ответ, может быть nil;
//   - auth — нужен ли токен.
func (c *Client) do(method, path string, in, out any, auth bool) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("не удалось закодировать запрос: %w", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("не удалось создать запрос: %w", err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		token := c.Token()
		if token == "" {
			return ErrNotLoggedIn
		}
		// Токен сессии передаётся в заголовке каждого защищённого запроса.
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("сервер недоступен: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{Status: resp.StatusCode}
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error != "" {
			apiErr.Message = e.Error
		} else {
			apiErr.Message = http.StatusText(resp.StatusCode)
		}
		// Сервер не признал токен — сессия закончилась, забываем его.
		if auth && resp.StatusCode == http.StatusUnauthorized {
			c.setToken("")
		}
		return apiErr
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("некорректный ответ сервера: %w", err)
		}
	}
	return nil
}

// ---------- авторизация ----------

type creds struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (c *Client) Register(login, password string) error {
	return c.do(http.MethodPost, "/register", creds{login, password}, nil, false)
}

// Login получает токен и сохраняет его для всех последующих запросов.
func (c *Client) Login(login, password string) error {
	var resp struct {
		Token string `json:"token"`
	}
	if err := c.do(http.MethodPost, "/login", creds{login, password}, &resp, false); err != nil {
		return err
	}
	if resp.Token == "" {
		return errors.New("сервер не вернул токен")
	}
	c.setToken(resp.Token)
	return nil
}

func (c *Client) Logout() error {
	err := c.do(http.MethodPost, "/logout", nil, nil, true)
	c.setToken("") // локально забываем токен в любом случае
	return err
}

// ---------- CRUD ----------

func (c *Client) List() ([]User, error) {
	var users []User
	err := c.do(http.MethodGet, "/users", nil, &users, true)
	return users, err
}

func (c *Client) Get(id int) (User, error) {
	var u User
	err := c.do(http.MethodGet, fmt.Sprintf("/users/%d", id), nil, &u, true)
	return u, err
}

func (c *Client) Create(u User) (User, error) {
	var created User
	err := c.do(http.MethodPost, "/users", u, &created, true)
	return created, err
}

func (c *Client) Update(u User) (User, error) {
	var updated User
	err := c.do(http.MethodPut, fmt.Sprintf("/users/%d", u.ID), u, &updated, true)
	return updated, err
}

func (c *Client) Delete(id int) error {
	return c.do(http.MethodDelete, fmt.Sprintf("/users/%d", id), nil, nil, true)
}
