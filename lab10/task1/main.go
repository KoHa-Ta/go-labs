// Задание 1. Хэширование данных.
//
//	go run ./task1 hash   -algo sha256 "строка"
//	go run ./task1 verify -algo sha256 "строка" <hex-хэш>
//	go run ./task1 verify            (интерактивно: спросит строку, алгоритм и хэш)
//	go run ./task1 list
package main

import (
	"bufio"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"flag"
	"fmt"
	"hash"
	"os"
	"sort"
	"strings"
)

// Реестр алгоритмов: имя -> конструктор hash.Hash.
var algos = map[string]func() hash.Hash{
	"md5":    md5.New,
	"sha1":   sha1.New,
	"sha256": sha256.New,
	"sha512": sha512.New,
}

func names() []string {
	n := make([]string, 0, len(algos))
	for k := range algos {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

// Sum считает хэш строки выбранным алгоритмом и возвращает hex.
func Sum(algo, s string) (string, error) {
	ctor, ok := algos[strings.ToLower(algo)]
	if !ok {
		return "", fmt.Errorf("неизвестный алгоритм %q (доступны: %s)", algo, strings.Join(names(), ", "))
	}
	h := ctor()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Verify сравнивает хэш строки с ожидаемым в постоянное время.
func Verify(algo, s, want string) (bool, error) {
	got, err := Sum(algo, s)
	if err != nil {
		return false, err
	}
	want = strings.ToLower(strings.TrimSpace(want))
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1, nil
}

func prompt(r *bufio.Reader, msg string) string {
	fmt.Print(msg)
	line, _ := r.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("использование: task1 hash|verify|list [-algo sha256] [строка] [хэш]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	algo := fs.String("algo", "sha256", "алгоритм: "+strings.Join(names(), ", "))
	fs.Parse(os.Args[2:])
	args := fs.Args()
	in := bufio.NewReader(os.Stdin)

	switch cmd {
	case "list":
		fmt.Println(strings.Join(names(), "\n"))
	case "hash":
		s := ""
		if len(args) > 0 {
			s = args[0]
		} else {
			s = prompt(in, "Введите строку: ")
		}
		sum, err := Sum(*algo, s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s(%q) = %s\n", strings.ToUpper(*algo), s, sum)
	case "verify":
		var s, want string
		if len(args) >= 2 {
			s, want = args[0], args[1]
		} else {
			s = prompt(in, "Введите строку: ")
			*algo = prompt(in, "Алгоритм ("+strings.Join(names(), "/")+"): ")
			want = prompt(in, "Введите хэш: ")
		}
		ok, err := Verify(*algo, s, want)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if ok {
			fmt.Println("✔ Хэш совпадает — данные не изменялись")
		} else {
			fmt.Println("✘ Хэш НЕ совпадает — данные изменены или хэш неверный")
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "неизвестная команда", cmd)
		os.Exit(2)
	}
}
