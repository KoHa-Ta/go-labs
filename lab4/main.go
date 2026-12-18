package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Задание 2: Функция для вычисления среднего возраста
func calculateAverageAge(people map[string]int) float64 {
	if len(people) == 0 {
		return 0.0 // Защита от деления на ноль
	}
	totalAge := 0
	for _, age := range people {
		totalAge += age
	}
	return float64(totalAge) / float64(len(people))
}

func main() {
	fmt.Println("=== Лабораторная работа 4 ===")
	reader := bufio.NewReader(os.Stdin)

	// Задание 1: Создание карты, добавление нового человека и вывод записей
	fmt.Println("\n--- Задание 1: Карта людей и возрастов ---")
	// Создаем карту с начальными данными
	people := map[string]int{
		"Алексей": 25,
		"Мария":   30,
	}
	// Добавляем нового человека
	people["Иван"] = 28

	// Выводим все записи на экран
	fmt.Println("Все записи в карте:")
	for name, age := range people {
		fmt.Printf("Имя: %s, Возраст: %d\n", name, age)
	}

	// Задание 2: Вызов функции вычисления среднего возраста
	fmt.Println("\n--- Задание 2: Средний возраст ---")
	avgAge := calculateAverageAge(people)
	fmt.Printf("Средний возраст всех людей: %.2f лет\n", avgAge)

	// Задание 3: Удаление записи из карты по заданному имени
	fmt.Println("\n--- Задание 3: Удаление записи ---")
	nameToDelete := "Мария"
	fmt.Printf("Удаляем запись для: %s\n", nameToDelete)
	delete(people, nameToDelete) // Встроенная функция delete()

	fmt.Println("Карта после удаления:")
	for name, age := range people {
		fmt.Printf("Имя: %s, Возраст: %d\n", name, age)
	}

	// Задание 4: Считывание строки и вывод в верхнем регистре
	fmt.Println("\n--- Задание 4: Верхний регистр ---")
	fmt.Print("Введите строку: ")
	inputStr, _ := reader.ReadString('\n')
	inputStr = strings.TrimSpace(inputStr) // Убираем символ переноса строки
	upperStr := strings.ToUpper(inputStr)
	fmt.Printf("Результат: %s\n", upperStr)

	// Задание 5: Считывание нескольких чисел и вывод их суммы
	fmt.Println("\n--- Задание 5: Сумма чисел ---")
	fmt.Print("Введите несколько чисел через пробел: ")
	numsInput, _ := reader.ReadString('\n')
	numsInput = strings.TrimSpace(numsInput)
	
	// Разбиваем строку по пробелам на отдельные числа
	numStrings := strings.Fields(numsInput)
	sum := 0
	for _, numStr := range numStrings {
		num, err := strconv.Atoi(numStr)
		if err == nil {
			sum += num
		} else {
			fmt.Printf("Предупреждение: '%s' не является числом и было пропущено.\n", numStr)
		}
	}
	fmt.Printf("Сумма введенных чисел: %d\n", sum)

	// Задание 6: Считывание массива чисел и вывод в обратном порядке
	fmt.Println("\n--- Задание 6: Обратный порядок ---")
	fmt.Print("Введите числа для массива через пробел: ")
	arrInput, _ := reader.ReadString('\n')
	arrInput = strings.TrimSpace(arrInput)
	arrStrings := strings.Fields(arrInput)

	var numbers []int
	for _, numStr := range arrStrings {
		num, err := strconv.Atoi(numStr)
		if err == nil {
			numbers = append(numbers, num)
		}
	}

	fmt.Print("Числа в обратном порядке: ")
	for i := len(numbers) - 1; i >= 0; i-- {
		fmt.Printf("%d ", numbers[i])
	}
	fmt.Println() // Финальный перенос строки
}