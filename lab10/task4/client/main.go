// TLS-клиент: проверяет сертификат сервера и предъявляет свой.
//
//	go run ./task4/client -msg "привет"
//	go run ./task4/client -cert certs/intruder.crt -key certs/intruder.key   (отказ сервера)
//	go run ./task4/client -addr 127.0.0.1:8443 -server-name evil.example      (отказ клиента)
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
	"time"
)

func main() {
	addr := flag.String("addr", "localhost:8443", "адрес сервера")
	dir := flag.String("certs", "certs", "каталог с сертификатами")
	crt := flag.String("cert", "", "клиентский сертификат (по умолчанию certs/client.crt)")
	key := flag.String("key", "", "клиентский ключ (по умолчанию certs/client.key)")
	sn := flag.String("server-name", "localhost", "имя, которое должно быть в сертификате сервера")
	msg := flag.String("msg", "hello over tls", "сообщение")
	flag.Parse()
	if *crt == "" {
		*crt = *dir + "/client.crt"
	}
	if *key == "" {
		*key = *dir + "/client.key"
	}

	cert, err := tls.LoadX509KeyPair(*crt, *key)
	if err != nil {
		log.Fatal(err)
	}
	caPEM, err := os.ReadFile(*dir + "/ca.crt")
	if err != nil {
		log.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(caPEM)

	cfg := &tls.Config{
		RootCAs:      roots,                   // доверяем ТОЛЬКО нашему CA
		Certificates: []tls.Certificate{cert}, // наш сертификат для mTLS
		ServerName:   *sn,                     // проверка имени хоста по SAN
		MinVersion:   tls.VersionTLS12,
		// InsecureSkipVerify НЕ ставим никогда: иначе проверка сертификата отключается.
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", *addr, cfg)
	if err != nil {
		log.Fatal("не удалось установить защищённое соединение: ", err)
	}
	defer conn.Close()

	st := conn.ConnectionState()
	srv := st.PeerCertificates[0]
	fmt.Printf("✔ сертификат сервера проверен: CN=%s, издатель=%s, %s, %s\n",
		srv.Subject.CommonName, srv.Issuer.CommonName, tls.VersionName(st.Version), tls.CipherSuiteName(st.CipherSuite))

	fmt.Fprintln(conn, *msg)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		// при отказе сервера (TLS 1.3) ошибка проявляется именно при первом чтении
		log.Fatal("сервер закрыл соединение: ", err)
	}
	fmt.Print("ответ: ", reply)
}
