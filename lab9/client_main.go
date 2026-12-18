package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab9/internal/client"
)

type app struct {
	api *client.Client
	in  *bufio.Reader
}

func main() {
	server := flag.String("server", "http://localhost:8080", "адрес сервера")
	flag.Parse()

	a := &app{api: client.New(*server), in: bufio.NewReader(os.Stdin)}
	a.run()
}

func (a *app) run() {
	for {
		a.printMenu()
		choice, ok := a.prompt("Ваш выбор")
		if !ok {
			return // конец ввода (Ctrl+D)
		}
		switch choice {
		case "1":
			a.register()
		case "2":
			a.login()
		case "3":
			a.logout()
		case "4":
			a.list()
		case "5":
			a.get()
		case "6":
			a.create()
		case "7":
			a.update()
		case "8":
			a.remove()
		case "0":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Нет такого пункта меню.")
		}
	}
}

func (a *app) printMenu() {
	status := "не авторизован"
	if a.api.LoggedIn() {
		status = "авторизован"
	}
	fmt.Printf("\n=== Управление пользователями [%s] ===\n", status)
	fmt.Println(" 1. Регистрация")
	fmt.Println(" 2. Вход")
	fmt.Println(" 3. Выход из аккаунта")
	fmt.Println(" 4. Показать всех пользователей")
	fmt.Println(" 5. Найти пользователя по ID")
	fmt.Println(" 6. Добавить пользователя")
	fmt.Println(" 7. Обновить пользователя")
	fmt.Println(" 8. Удалить пользователя")
	fmt.Println(" 0. Выход из программы")
}

// ---------- ввод ----------

func (a *app) prompt(label string) (string, bool) {
	fmt.Printf("%s: ", label)
	line, err := a.in.ReadString('\n')
	if err != nil && line == "" {
		return "", false
	}
	return strings.TrimSpace(line), true
}

func (a *app) promptInt(label string) (int, bool) {
	s, ok := a.prompt(label)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		fmt.Println("Нужно ввести целое число.")
		return 0, false
	}
	return n, true
}

// ---------- действия меню ----------

func (a *app) fail(err error) { fmt.Println("✗", client.FriendlyError(err)) }

func (a *app) register() {
	login, _ := a.prompt("Логин")
	pass, _ := a.prompt("Пароль")
	if err := a.api.Register(login, pass); err != nil {
		a.fail(err)
		return
	}
	fmt.Println("✓ Регистрация выполнена. Теперь войдите (пункт 2).")
}

func (a *app) login() {
	login, _ := a.prompt("Логин")
	pass, _ := a.prompt("Пароль")
	if err := a.api.Login(login, pass); err != nil {
		a.fail(err)
		return
	}
	fmt.Println("✓ Вход выполнен, токен сессии сохранён.")
}

func (a *app) logout() {
	if err := a.api.Logout(); err != nil {
		a.fail(err)
		return
	}
	fmt.Println("✓ Вы вышли из аккаунта.")
}

func (a *app) list() {
	users, err := a.api.List()
	if err != nil {
		a.fail(err)
		return
	}
	client.PrintUsers(os.Stdout, users)
}

func (a *app) get() {
	id, ok := a.promptInt("ID")
	if !ok {
		return
	}
	u, err := a.api.Get(id)
	if err != nil {
		a.fail(err)
		return
	}
	client.PrintUser(os.Stdout, u)
}

func (a *app) create() {
	name, _ := a.prompt("Имя")
	email, _ := a.prompt("Email")
	age, ok := a.promptInt("Возраст")
	if !ok {
		return
	}
	u, err := a.api.Create(client.User{Name: name, Email: email, Age: age})
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Printf("✓ Пользователь создан с ID %d\n", u.ID)
}

// update: сначала получаем текущие данные, пустой ввод оставляет поле без изменений.
func (a *app) update() {
	id, ok := a.promptInt("ID")
	if !ok {
		return
	}
	cur, err := a.api.Get(id)
	if err != nil {
		a.fail(err)
		return
	}
	fmt.Println("Текущие данные:")
	client.PrintUser(os.Stdout, cur)
	fmt.Println("(Enter — оставить без изменений)")

	if s, _ := a.prompt("Новое имя"); s != "" {
		cur.Name = s
	}
	if s, _ := a.prompt("Новый email"); s != "" {
		cur.Email = s
	}
	if s, _ := a.prompt("Новый возраст"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println("Возраст должен быть числом, обновление отменено.")
			return
		}
		cur.Age = n
	}
	if _, err := a.api.Update(cur); err != nil {
		a.fail(err)
		return
	}
	fmt.Println("✓ Данные обновлены.")
}

func (a *app) remove() {
	id, ok := a.promptInt("ID")
	if !ok {
		return
	}
	if ans, _ := a.prompt(fmt.Sprintf("Удалить пользователя %d? (y/n)", id)); !strings.EqualFold(ans, "y") {
		fmt.Println("Отменено.")
		return
	}
	if err := a.api.Delete(id); err != nil {
		a.fail(err)
		return
	}
	fmt.Println("✓ Пользователь удалён.")
}
