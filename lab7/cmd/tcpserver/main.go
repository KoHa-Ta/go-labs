// Задания 1 и 3: TCP-сервер с горутинами на каждое соединение и graceful shutdown.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	addr := flag.String("addr", ":9000", "адрес для прослушивания")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("не удалось слушать %s: %v", *addr, err)
	}
	log.Printf("TCP-сервер слушает %s", *addr)

	// ctx отменяется по Ctrl+C или SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Закрытие listener прерывает блокирующий Accept().
	go func() {
		<-ctx.Done()
		log.Println("получен сигнал остановки, закрываю listener...")
		ln.Close()
	}()

	var (
		wg    sync.WaitGroup // считает активные обработчики
		mu    sync.Mutex     // защищает conns
		conns = make(map[net.Conn]struct{})
	)

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				break // штатная остановка
			}
			log.Printf("ошибка Accept: %v", err)
			continue
		}

		mu.Lock()
		conns[conn] = struct{}{}
		mu.Unlock()

		wg.Add(1)
		go func() { // отдельная горутина на каждого клиента
			defer wg.Done()
			defer func() {
				mu.Lock()
				delete(conns, conn)
				mu.Unlock()
			}()
			handle(conn)
		}()
	}

	// Graceful shutdown: «будим» все обработчики, заблокированные на чтении.
	mu.Lock()
	for c := range conns {
		c.SetReadDeadline(time.Now())
	}
	mu.Unlock()

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
		log.Println("все соединения закрыты корректно")
	case <-time.After(5 * time.Second):
		log.Println("таймаут: закрываю оставшиеся соединения принудительно")
		mu.Lock()
		for c := range conns {
			c.Close()
		}
		mu.Unlock()
		<-done
	}
	log.Println("сервер остановлен")
}

func handle(conn net.Conn) {
	defer conn.Close()
	remote := conn.RemoteAddr()
	log.Printf("[%s] подключился", remote)

	msg, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			// Прочитать сообщение не успели из-за остановки сервера.
			fmt.Fprintln(conn, "SERVER: сервер останавливается, соединение закрыто")
		} else {
			log.Printf("[%s] ошибка чтения: %v", remote, err)
		}
		return
	}

	fmt.Printf("[%s] сообщение: %s", remote, msg)
	fmt.Fprintf(conn, "OK: сообщение получено (%d байт)\n", len(msg))
	log.Printf("[%s] отключился", remote)
}
