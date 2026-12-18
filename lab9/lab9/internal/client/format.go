package client

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// PrintUsers выводит список пользователей в виде выровненной таблицы.
func PrintUsers(w io.Writer, users []User) {
	if len(users) == 0 {
		fmt.Fprintln(w, "Список пуст.")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "ID\tИмя\tEmail\tВозраст")
	fmt.Fprintln(tw, "--\t---\t-----\t-------")
	for _, u := range users {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%d\n", u.ID, u.Name, u.Email, u.Age)
	}
	tw.Flush()
	fmt.Fprintf(w, "Всего: %d\n", len(users))
}

// PrintUser выводит одного пользователя.
func PrintUser(w io.Writer, u User) {
	fmt.Fprintf(w, "ID: %d\nИмя: %s\nEmail: %s\nВозраст: %d\n", u.ID, u.Name, u.Email, u.Age)
}

// FriendlyError превращает ошибку в понятное пользователю сообщение.
func FriendlyError(err error) string {
	if apiErr, ok := err.(*APIError); ok {
		switch apiErr.Status {
		case 401:
			return "Нет доступа: " + apiErr.Message + ". Войдите заново (пункт 2)."
		case 404:
			return "Не найдено: " + apiErr.Message
		case 400:
			return "Неверные данные: " + apiErr.Message
		case 409:
			return "Конфликт: " + apiErr.Message
		}
	}
	return err.Error()
}
