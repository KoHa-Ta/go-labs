package main

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresStore struct{ db *sql.DB }

func NewPostgresStore(db *sql.DB) *PostgresStore { return &PostgresStore{db: db} }

// Migrate создаёт таблицу, если её ещё нет.
func (s *PostgresStore) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS users (
	id         BIGSERIAL PRIMARY KEY,
	name       TEXT        NOT NULL,
	email      TEXT        NOT NULL UNIQUE,
	age        INT         NOT NULL CHECK (age BETWEEN 1 AND 150),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_users_age ON users (age);`)
	return err
}

const userCols = "id, name, email, age, created_at"

func scanUser(row interface{ Scan(...any) error }) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Age, &u.CreatedAt)
	return u, err
}

// mapErr переводит ошибки драйвера в доменные.
func mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return ErrEmailTaken
	}
	return err
}

func nullInt(p *int) sql.NullInt32 {
	if p == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(*p), Valid: true}
}

func (s *PostgresStore) List(ctx context.Context, p ListParams) ([]User, int, error) {
	const where = `
WHERE ($1 = '' OR name ILIKE '%' || $1 || '%')
  AND ($2::int IS NULL OR age >= $2)
  AND ($3::int IS NULL OR age <= $3)`

	var total int
	if err := s.db.QueryRowContext(ctx,
		"SELECT count(*) FROM users"+where, p.Name, nullInt(p.MinAge), nullInt(p.MaxAge),
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		"SELECT "+userCols+" FROM users"+where+" ORDER BY id LIMIT $4 OFFSET $5",
		p.Name, nullInt(p.MinAge), nullInt(p.MaxAge), p.Limit, p.Offset())
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

func (s *PostgresStore) Get(ctx context.Context, id int64) (User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx,
		"SELECT "+userCols+" FROM users WHERE id = $1", id))
	return u, mapErr(err)
}

func (s *PostgresStore) Create(ctx context.Context, in UserInput) (User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx,
		"INSERT INTO users (name, email, age) VALUES ($1, $2, $3) RETURNING "+userCols,
		in.Name, in.Email, in.Age))
	return u, mapErr(err)
}

func (s *PostgresStore) Update(ctx context.Context, id int64, in UserInput) (User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx,
		"UPDATE users SET name = $2, email = $3, age = $4 WHERE id = $1 RETURNING "+userCols,
		id, in.Name, in.Email, in.Age))
	return u, mapErr(err)
}

func (s *PostgresStore) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
