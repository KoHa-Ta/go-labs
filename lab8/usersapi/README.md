# Users API (Go + PostgreSQL)

## Запуск
```bash
docker compose up -d          # PostgreSQL
go mod tidy                   # скачать зависимости
go run .                      # сервер на :8080 (таблица создаётся автоматически)
go test ./... -cover          # тесты (БД не нужна)
```
Переменные окружения: `DATABASE_URL`, `PORT` (по умолчанию 8080).

## Маршруты
| Метод | Путь | Описание | Успех |
|---|---|---|---|
| GET | /users | список; `page`, `limit`, `name`, `min_age`, `max_age` | 200 |
| GET | /users/{id} | один пользователь | 200 |
| POST | /users | создать `{name,email,age}` | 201 + Location |
| PUT | /users/{id} | заменить `{name,email,age}` | 200 |
| DELETE | /users/{id} | удалить | 204 |

Полная спецификация — `openapi.yaml` (можно открыть в https://editor.swagger.io).

## Примеры
```bash
curl -X POST localhost:8080/users -H 'Content-Type: application/json' \
  -d '{"name":"Alice Smith","email":"alice@example.com","age":25}'

curl 'localhost:8080/users?name=ali&min_age=20&max_age=40&page=1&limit=5'
curl localhost:8080/users/1
curl -X PUT localhost:8080/users/1 -H 'Content-Type: application/json' \
  -d '{"name":"Alice S.","email":"alice@example.com","age":26}'
curl -X DELETE localhost:8080/users/1
```

## Формат ошибок
```json
{"error": {"code": "validation_error", "message": "validation failed",
           "fields": {"email": "must be a valid email address"}}}
```
Коды: `400 invalid_id/invalid_json`, `404 not_found`, `409 email_taken`,
`422 validation_error`, `500 internal_error`.
