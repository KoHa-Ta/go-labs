# Лабораторная работа 7 (Go 1.22+)

    go mod tidy                      # подтянуть gorilla/websocket

    go run ./cmd/tcpserver           # задания 1 и 3 (порт 9000)
    go run ./cmd/tcpclient           # задание 2
    go run ./cmd/httpserver          # задания 4 и 5 (порт 8080)
    go run ./cmd/wschat              # задание 6 (http://localhost:8081)

Проверка HTTP:

    curl http://localhost:8080/hello
    curl -X POST http://localhost:8080/data -H "Content-Type: application/json" -d '{"name":"Ivan","age":20}'
