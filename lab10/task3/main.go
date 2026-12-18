// Задание 3. Асимметричная криптография и цифровая подпись (RSA-PSS, SHA-256).
//
//	go run ./task3 genkeys -name alice          -> keys/alice_private.pem, keys/alice_public.pem
//	go run ./task3 sign    -priv keys/alice_private.pem "сообщение"   -> base64-подпись
//	go run ./task3 verify  -pub  keys/alice_public.pem  "сообщение" <подпись>
//	go run ./task3 demo                          (Алиса -> Боб, в том числе подделка)
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// ---------- работа с ключами ----------

func GenerateKeys(dir, name string) (privPath, pubPath string, err error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	privDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return
	}
	privPath = filepath.Join(dir, name+"_private.pem")
	pubPath = filepath.Join(dir, name+"_public.pem")
	// закрытый ключ — только владельцу (0600)
	if err = os.WriteFile(privPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER}), 0o600); err != nil {
		return
	}
	err = os.WriteFile(pubPath, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}), 0o644)
	return
}

func LoadPrivate(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(data)
	if blk == nil {
		return nil, errors.New("не PEM-файл")
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("ключ не RSA")
	}
	return rk, nil
}

func LoadPublic(path string) (*rsa.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(data)
	if blk == nil {
		return nil, errors.New("не PEM-файл")
	}
	k, err := x509.ParsePKIXPublicKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	rk, ok := k.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("ключ не RSA")
	}
	return rk, nil
}

// ---------- подпись ----------

func Sign(priv *rsa.PrivateKey, msg []byte) (string, error) {
	digest := sha256.Sum256(msg)
	sig, err := rsa.SignPSS(rand.Reader, priv, crypto.SHA256, digest[:], nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func Verify(pub *rsa.PublicKey, msg []byte, sigB64 string) error {
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(msg)
	return rsa.VerifyPSS(pub, crypto.SHA256, digest[:], sig, nil)
}

// SignedMessage — то, что Алиса «отправляет по сети» Бобу.
type SignedMessage struct {
	From      string `json:"from"`
	Text      string `json:"text"`
	Signature string `json:"signature"`
}

func demo() error {
	dir := "keys"
	fmt.Println("1) Алиса и Боб генерируют пары ключей и сохраняют их в", dir+"/")
	for _, n := range []string{"alice", "bob"} {
		priv, pub, err := GenerateKeys(dir, n)
		if err != nil {
			return err
		}
		fmt.Printf("   %s: %s, %s\n", n, priv, pub)
	}
	alicePriv, _ := LoadPrivate(filepath.Join(dir, "alice_private.pem"))
	alicePub, _ := LoadPublic(filepath.Join(dir, "alice_public.pem"))
	bobPriv, _ := LoadPrivate(filepath.Join(dir, "bob_private.pem"))
	bobPub, _ := LoadPublic(filepath.Join(dir, "bob_public.pem"))

	// канал связи — просто JSON-байты (в реальности: сеть, файл, почта)
	send := func(m SignedMessage) []byte { b, _ := json.Marshal(m); return b }

	fmt.Println("\n2) Алиса подписывает сообщение своим закрытым ключом и отправляет Бобу")
	text := "Боб, перевод 100 руб. одобрен"
	sig, err := Sign(alicePriv, []byte(text))
	if err != nil {
		return err
	}
	wire := send(SignedMessage{From: "alice", Text: text, Signature: sig})
	fmt.Println("   по сети ушло:", string([]rune(string(wire))[:60])+"...")

	fmt.Println("\n3) Боб получает сообщение и проверяет подпись ОТКРЫТЫМ ключом Алисы")
	var got SignedMessage
	json.Unmarshal(wire, &got)
	report := func(who string, err error) {
		if err == nil {
			fmt.Printf("   ✔ %s\n", who)
		} else {
			fmt.Printf("   ✘ %s: %v\n", who, err)
		}
	}
	report("подпись Алисы верна", Verify(alicePub, []byte(got.Text), got.Signature))

	fmt.Println("\n4) Злоумышленник меняет текст (100 -> 100000)")
	report("проверка изменённого текста", Verify(alicePub, []byte("Боб, перевод 100000 руб. одобрен"), got.Signature))

	fmt.Println("\n5) Проверка чужим ключом (подпись не от Алисы)")
	report("проверка открытым ключом Боба", Verify(bobPub, []byte(got.Text), got.Signature))

	fmt.Println("\n6) Боб отвечает Алисе — теперь роли меняются местами")
	reply := "Алиса, получил, спасибо"
	rsig, _ := Sign(bobPriv, []byte(reply))
	report("Алиса проверяет подпись Боба", Verify(bobPub, []byte(reply), rsig))
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("использование: task3 genkeys|sign|verify|demo")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	name := fs.String("name", "user", "имя владельца ключей (genkeys)")
	dir := fs.String("dir", "keys", "каталог для ключей (genkeys)")
	privPath := fs.String("priv", "", "закрытый ключ (sign)")
	pubPath := fs.String("pub", "", "открытый ключ (verify)")
	fs.Parse(os.Args[2:])
	args := fs.Args()
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}

	switch cmd {
	case "genkeys":
		a, b, err := GenerateKeys(*dir, *name)
		if err != nil {
			fail(err)
		}
		fmt.Println("создано:", a, b)
	case "sign":
		if *privPath == "" || len(args) < 1 {
			fail(errors.New("нужны -priv и сообщение"))
		}
		k, err := LoadPrivate(*privPath)
		if err != nil {
			fail(err)
		}
		s, err := Sign(k, []byte(args[0]))
		if err != nil {
			fail(err)
		}
		fmt.Println(s)
	case "verify":
		if *pubPath == "" || len(args) < 2 {
			fail(errors.New("нужны -pub, сообщение и подпись"))
		}
		k, err := LoadPublic(*pubPath)
		if err != nil {
			fail(err)
		}
		if err := Verify(k, []byte(args[0]), args[1]); err != nil {
			fmt.Println("✘ подпись НЕВЕРНА")
			os.Exit(1)
		}
		fmt.Println("✔ подпись верна")
	case "demo":
		if err := demo(); err != nil {
			fail(err)
		}
	default:
		fail(errors.New("неизвестная команда " + cmd))
	}
}
