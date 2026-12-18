// Задание 2: TCP-клиент.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", "localhost:9000", "адрес сервера")
	flag.Parse()

	fmt.Print("Введите сообщение: ")
	text, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && text == "" {
		log.Fatalf("ошибка ввода: %v", err)
	}
	text = strings.TrimRight(text, "\r\n")

	conn, err := net.DialTimeout("tcp", *addr, 5*time.Second)
	if err != nil {
		log.Fatalf("не удалось подключиться: %v", err)
	}
	defer conn.Close() // соединение закроется после получения ответа

	if _, err := fmt.Fprintf(conn, "%s\n", text); err != nil {
		log.Fatalf("ошибка отправки: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatalf("ошибка чтения ответа: %v", err)
	}
	fmt.Print("Ответ сервера: ", reply)
}
