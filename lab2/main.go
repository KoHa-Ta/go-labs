package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Структура Rectangle
type Rectangle struct {
	Width  float64
	Height float64
}

// Метод для вычисления площади прямоугольника
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Функция определения знака числа
func checkSign(num int) string {
	if num > 0 {
		return "Positive"
	} else if num < 0 {
		return "Negative"
	}
	return "Zero"
}

// Функция для возврата длины строки
func getStringLength(s string) int {
	return utf8.RuneCountInString(s)
}

// Функция для вычисления среднего значения двух целых чисел
func average(a, b int) float64 {
	return float64(a+b) / 2.0
}

func main() {
	fmt.Println("=== Лабораторная работа 2 ===")

	// Четное или нечетное число
	fmt.Println("\n--- Задание 1: Четное или нечетное ---")
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите целое число: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	num, err := strconv.Atoi(input)

	if err != nil {
		fmt.Println("Ошибка: пожалуйста, введите корректное целое число.")
	} else {
		if num%2 == 0 {
			fmt.Printf("Число %d является четным.\n", num)
		} else {
			fmt.Printf("Число %d является нечетным.\n", num)
		}
	}

	// Проверка знака числа
	fmt.Println("\n--- Задание 2: Определение знака числа ---")
	testNumbers := []int{10, -5, 0}
	for _, n := range testNumbers {
		fmt.Printf("Число %d: %s\n", n, checkSign(n))
	}

	// Вывод чисел от 1 до 10 с помощью цикла for
	fmt.Println("\n--- Задание 3: Цикл for (1 до 10) ---")
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println() // Перенос строки для красоты

	// Длина строки
	fmt.Println("\n--- Задание 4: Длина строки ---")
	text := "Привет, мир!"
	length := getStringLength(text)
	fmt.Printf("Строка: \"%s\"\nДлина строки: %d символов\n", text, length)

	// Площадь прямоугольника
	fmt.Println("\n--- Задание 5: Площадь прямоугольника ---")
	rect := Rectangle{Width: 5.5, Height: 3.0}
	fmt.Printf("Прямоугольник (Ширина: %.1f, Высота: %.1f)\n", rect.Width, rect.Height)
	fmt.Printf("Площадь: %.2f\n", rect.Area())

	// Среднее значение двух чисел
	fmt.Println("\n--- Задание 6: Среднее значение двух чисел ---")
	a, b := 7, 10
	avg := average(a, b)
	fmt.Printf("Среднее значение чисел %d и %d: %.2f\n", a, b, avg)
}