// Задания 5 и 6: защищённый REST API (JWT + роли, сессии + CSRF).
//
//	JWT_SECRET=<не короче 32 символов> go run ./task56 -addr :8080
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес")
	secure := flag.Bool("secure-cookie", false, "ставить Secure на cookie (нужен HTTPS)")
	flag.Parse()

	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) < 32 {
		// Секрет не задан → случайный на время жизни процесса (токены перезапуск не переживут).
		secret = []byte(randomToken(32))
		log.Println("JWT_SECRET не задан (или короче 32 байт): использую случайный секрет")
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           NewServer(secret, *secure).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	log.Println("API слушает", *addr, "(демо-пользователи: admin/admin123, alice/alice123)")
	log.Fatal(srv.ListenAndServe())
}
