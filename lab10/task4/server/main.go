// TLS-сервер с взаимной аутентификацией (mTLS). Эхо-сервер: строку клиента
// возвращает в верхнем регистре, подставляя CN из клиентского сертификата.
//
//	go run ./task4/server -addr :8443
package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", ":8443", "адрес прослушивания")
	dir := flag.String("certs", "certs", "каталог с сертификатами")
	flag.Parse()

	cert, err := tls.LoadX509KeyPair(*dir+"/server.crt", *dir+"/server.key")
	if err != nil {
		log.Fatal("не удалось загрузить сертификат сервера: ", err)
	}
	caPEM, err := os.ReadFile(*dir + "/ca.crt")
	if err != nil {
		log.Fatal(err)
	}
	clientCAs := x509.NewCertPool()
	clientCAs.AppendCertsFromPEM(caPEM)

	cfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
		// Взаимная аутентификация: клиент ОБЯЗАН предъявить сертификат,
		// подписанный нашим CA. Иначе рукопожатие завершится ошибкой.
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  clientCAs,
	}

	ln, err := tls.Listen("tcp", *addr, cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("TLS-сервер слушает", *addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("accept:", err)
			continue
		}
		go handle(conn)
	}
}

func handle(c net.Conn) {
	defer c.Close()
	tc := c.(*tls.Conn)
	c.SetDeadline(time.Now().Add(30 * time.Second))
	// Рукопожатие происходит лениво — запускаем явно, чтобы увидеть ошибку.
	if err := tc.Handshake(); err != nil {
		log.Printf("[%s] рукопожатие отклонено: %v", c.RemoteAddr(), err)
		return
	}
	st := tc.ConnectionState()
	cn := st.PeerCertificates[0].Subject.CommonName
	log.Printf("[%s] подключился клиент CN=%q, %s", c.RemoteAddr(), cn, tls.VersionName(st.Version))

	sc := bufio.NewScanner(c)
	for sc.Scan() {
		line := sc.Text()
		log.Printf("[%s] получено: %q", cn, line)
		fmt.Fprintf(c, "%s: %s\n", cn, strings.ToUpper(line))
	}
}
