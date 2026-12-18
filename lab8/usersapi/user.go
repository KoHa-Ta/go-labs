package main

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

// User — сущность, хранящаяся в БД и возвращаемая клиенту.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
}

// UserInput — тело запроса POST/PUT.
type UserInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// Normalize чистит пробелы и приводит email к нижнему регистру.
func (in *UserInput) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
}

// Validate возвращает ошибку со списком проблемных полей (или nil).
func (in *UserInput) Validate() *ValidationError {
	fields := map[string]string{}

	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 100 {
		fields["name"] = "length must be between 2 and 100 characters"
	}
	if addr, err := mail.ParseAddress(in.Email); err != nil || addr.Address != in.Email {
		fields["email"] = "must be a valid email address"
	}
	if in.Age < minAge || in.Age > maxAge {
		fields["age"] = "must be between 1 and 150"
	}

	if len(fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: fields}
}

const (
	minAge = 1
	maxAge = 150
)
