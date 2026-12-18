// Генератор тестовой PKI для задания 4: корневой CA, сертификат сервера, сертификат клиента.
//
//	go run ./task4/certgen            -> каталог certs/
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

func newKey() *ecdsa.PrivateKey {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	return k
}

func serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	return n
}

func writePEM(path, typ string, der []byte, mode os.FileMode) {
	data := pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der})
	if err := os.WriteFile(path, data, mode); err != nil {
		log.Fatal(err)
	}
}

func saveKey(path string, k *ecdsa.PrivateKey) {
	der, err := x509.MarshalECPrivateKey(k)
	if err != nil {
		log.Fatal(err)
	}
	writePEM(path, "EC PRIVATE KEY", der, 0o600)
}

func main() {
	dir := "certs"
	os.MkdirAll(dir, 0o700)
	now := time.Now().Add(-time.Minute)

	// 1. Корневой центр сертификации
	caKey := newKey()
	caTpl := &x509.Certificate{
		SerialNumber:          serial(),
		Subject:               pkix.Name{CommonName: "Lab10 Root CA", Organization: []string{"Lab10"}},
		NotBefore:             now,
		NotAfter:              now.AddDate(5, 0, 0),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
	if err != nil {
		log.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	writePEM(filepath.Join(dir, "ca.crt"), "CERTIFICATE", caDER, 0o644)
	saveKey(filepath.Join(dir, "ca.key"), caKey)

	// 2. Сертификат сервера (SAN обязателен: Go проверяет именно SAN, а не CN)
	issue := func(name string, cn string, usage x509.ExtKeyUsage, dns []string, ips []net.IP) {
		k := newKey()
		tpl := &x509.Certificate{
			SerialNumber: serial(),
			Subject:      pkix.Name{CommonName: cn, Organization: []string{"Lab10"}},
			NotBefore:    now,
			NotAfter:     now.AddDate(1, 0, 0),
			KeyUsage:     x509.KeyUsageDigitalSignature,
			ExtKeyUsage:  []x509.ExtKeyUsage{usage},
			DNSNames:     dns,
			IPAddresses:  ips,
		}
		der, err := x509.CreateCertificate(rand.Reader, tpl, caCert, &k.PublicKey, caKey)
		if err != nil {
			log.Fatal(err)
		}
		writePEM(filepath.Join(dir, name+".crt"), "CERTIFICATE", der, 0o644)
		saveKey(filepath.Join(dir, name+".key"), k)
	}
	issue("server", "localhost", x509.ExtKeyUsageServerAuth,
		[]string{"localhost"}, []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")})
	// 3. Сертификат клиента (ExtKeyUsageClientAuth)
	issue("client", "lab10-client", x509.ExtKeyUsageClientAuth, nil, nil)
	// 4. «Чужой» клиент, подписанный ДРУГИМ CA — для демонстрации отказа
	evilCA := newKey()
	evilTpl := &x509.Certificate{SerialNumber: serial(), Subject: pkix.Name{CommonName: "Evil CA"},
		NotBefore: now, NotAfter: now.AddDate(1, 0, 0), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign}
	evilDER, _ := x509.CreateCertificate(rand.Reader, evilTpl, evilTpl, &evilCA.PublicKey, evilCA)
	evilCert, _ := x509.ParseCertificate(evilDER)
	ek := newKey()
	etpl := &x509.Certificate{SerialNumber: serial(), Subject: pkix.Name{CommonName: "intruder"},
		NotBefore: now, NotAfter: now.AddDate(1, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	eder, _ := x509.CreateCertificate(rand.Reader, etpl, evilCert, &ek.PublicKey, evilCA)
	writePEM(filepath.Join(dir, "intruder.crt"), "CERTIFICATE", eder, 0o644)
	saveKey(filepath.Join(dir, "intruder.key"), ek)

	fmt.Println("Готово. Файлы в", dir+"/: ca.crt ca.key server.* client.* intruder.*")
}
