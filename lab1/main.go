package main

import (
	"fmt"
	"time"
)

func sumAndDifference(a, b float64) (float64, float64) {
	return a + b, a - b
}

func main() {
	fmt.Println("=== Лабораторная работа 1 ===")

	fmt.Println("\n--- Задание 1: Текущая дата и время ---")
	currentTime := time.Now()
	fmt.Println("Текущее время и дата:", currentTime.Format("2006-01-02 15:04:05"))

	fmt.Println("\n--- Задание 2: Переменные разных типов ---")
	var intVar int = 42
	var floatVar float64 = 3.14
	var stringVar string = "Привет, Go!"
	var boolVar bool = true

	fmt.Printf("int: %d\n", intVar)
	fmt.Printf("float64: %f\n", floatVar)
	fmt.Printf("string: %s\n", stringVar)
	fmt.Printf("bool: %t\n", boolVar)

	fmt.Println("\n--- Задание 3: Краткая форма объявления ---")
	shortInt := 100
	shortFloat := 2.718
	shortString := "Краткая форма"
	shortBool := false

	fmt.Printf("shortInt: %d\n", shortInt)
	fmt.Printf("shortFloat: %f\n", shortFloat)
	fmt.Printf("shortString: %s\n", shortString)
	fmt.Printf("shortBool: %t\n", shortBool)

	fmt.Println("\n--- Задание 4: Арифметические операции ---")
	num1 := 15
	num2 := 4

	fmt.Printf("Числа: %d и %d\n", num1, num2)
	fmt.Printf("Сложение: %d + %d = %d\n", num1, num2, num1+num2)
	fmt.Printf("Вычитание: %d - %d = %d\n", num1, num2, num1-num2)
	fmt.Printf("Умножение: %d * %d = %d\n", num1, num2, num1*num2)
	fmt.Printf("Деление: %d / %d = %d\n", num1, num2, num1/num2)
	fmt.Printf("Остаток от деления: %d %% %d = %d\n", num1, num2, num1%num2)

	fmt.Println("\n--- Задание 5: Функция суммы и разности (float64) ---")
	floatA := 10.5
	floatB := 4.2
	sum, diff := sumAndDifference(floatA, floatB)
	fmt.Printf("Числа: %.1f и %.1f\n", floatA, floatB)
	fmt.Printf("Сумма: %.2f\n", sum)
	fmt.Printf("Разность: %.2f\n", diff)

	fmt.Println("\n--- Задание 6: Среднее значение трех чисел ---")
	a := 10.0
	b := 20.0
	c := 30.0
	average := (a + b + c) / 3
	fmt.Printf("Числа: %.1f, %.1f, %.1f\n", a, b, c)
	fmt.Printf("Среднее значение: %.2f\n", average)
}