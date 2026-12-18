# Лабораторная работа 9 — клиент для REST-сервера (Go)

## Запуск
    go run ./cmd/server                 # терминал 1: сервер на :8080
    go run ./cmd/client                 # терминал 2: первый клиент
    go run ./cmd/client                 # терминал 3: второй клиент (одновременно)
    go run ./cmd/client -server http://host:port   # другой адрес сервера

## Тесты
    go test -race -v ./...

## Структура
    cmd/server/main.go            запуск сервера
    cmd/client/main.go            консольное меню
    internal/server/server.go     REST API + авторизация по токену
    internal/client/client.go     HTTP-клиент: запросы, токен, ошибки
    internal/client/format.go     форматирование вывода и текст ошибок
    internal/client/client_test.go тесты

## API
    POST   /register      {login,password}      открытый
    POST   /login         {login,password} -> {token}   открытый
    POST   /logout                              Bearer
    GET    /users                               Bearer
    GET    /users/{id}                          Bearer
    POST   /users         {name,email,age}      Bearer
    PUT    /users/{id}    {name,email,age}      Bearer
    DELETE /users/{id}                          Bearer
