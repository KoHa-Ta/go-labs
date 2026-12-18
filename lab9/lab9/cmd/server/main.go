package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"lab9/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес, на котором слушает сервер")
	flag.Parse()

	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New().Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("сервер запущен на %s", *addr)
	log.Fatal(srv.ListenAndServe())
}
