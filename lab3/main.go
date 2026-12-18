package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab3/mathutils"   // Импорт нашего локального пакета
	"lab3/stringutils" // Импорт нашего локального пакета
)

func main() {
	fmt.Println("=== Лабораторная работа 3 ===")

	fmt.Println("\n--- Задание 1 и 2: Факториал числа ---")
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите целое неотрицательное число для вычисления факториала: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	num, err := strconv.Atoi(input)

	if err != nil || num < 0 {
		fmt.Println("Ошибка: введите корректное неотрицательное целое число.")
	} else {
		result := mathutils.Factorial(num)
		fmt.Printf("Факториал числа %d равен: %d\n", num, result)
	}

	// Использование пакета stringutils
	fmt.Println("\n--- Задание 3: Переворот строки ---")
	originalString := "Привет, мир!"
	reversedString := stringutils.Reverse(originalString)
	fmt.Printf("Оригинал: %s\n", originalString)
	fmt.Printf("Перевернутая: %s\n", reversedString)

	fmt.Println("\n--- Задание 4: Массив из 5 чисел ---")
	var arr [5]int
	for i := 0; i < len(arr); i++ {
		arr[i] = (i + 1) * 10 // Заполняем значениями 10, 20, 30, 40, 50
	}
	fmt.Println("Исходный массив:", arr)

	fmt.Println("\n--- Задание 5: Операции со срезом ---")
	// Создаем срез на основе массива
	slice := arr[:]
	fmt.Println("Срез из массива:", slice)

	// Добавление append
	slice = append(slice, 60, 70)
	fmt.Println("Срез после добавления 60, 70:", slice)

	// Удалим элемент с индексом 2, т.е. число 30)
	indexToRemove := 2
	// Удаление элемента из среза выполняется путем слияния двух под-срезов
	slice = append(slice[:indexToRemove], slice[indexToRemove+1:]...)
	fmt.Printf("Срез после удаления элемента с индексом %d: %v\n", indexToRemove, slice)

	fmt.Println("\n--- Задание 6: Поиск самой длинной строки ---")
	words := []string{"яблоко", "банан", "апельсин", "груша", "мандарин"}
	fmt.Println("Срез строк:", words)

	longestWord := ""
	for _, word := range words {
		if len(word) > len(longestWord) {
			longestWord = word
		}
	}
	fmt.Printf("Самая длинная строка: \"%s\" (длина: %d)\n", longestWord, len(longestWord))
}