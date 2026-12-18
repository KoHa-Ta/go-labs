package main

import "context"

// ListParams — параметры фильтрации и пагинации.
type ListParams struct {
	Name   string // подстрока имени, без учёта регистра
	MinAge *int
	MaxAge *int
	Page   int // с 1
	Limit  int
}

func (p ListParams) Offset() int { return (p.Page - 1) * p.Limit }

// UserStore — абстракция хранилища. Благодаря ей хендлеры
// тестируются без реальной БД.
type UserStore interface {
	List(ctx context.Context, p ListParams) (users []User, total int, err error)
	Get(ctx context.Context, id int64) (User, error)
	Create(ctx context.Context, in UserInput) (User, error)
	Update(ctx context.Context, id int64, in UserInput) (User, error)
	Delete(ctx context.Context, id int64) error
}
