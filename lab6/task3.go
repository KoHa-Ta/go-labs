// Задание 3. select: приём из нескольких каналов.
// Горутина-генератор выдаёт случайные числа, горутина-проверяющая сообщает об их чётности.
package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Горутина 1: генерирует случайные числа, отправляет их main и проверяющей горутине.
func generator(count int, numbers chan<- int, toChecker chan<- int) {
	defer close(numbers)
	defer close(toChecker)
	for i := 0; i < count; i++ {
		v := rand.Intn(100)
		numbers <- v
		toChecker <- v
		time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
	}
}

// Горутина 2: определяет чётность и отправляет текстовое сообщение.
func parityChecker(in <-chan int, messages chan<- string) {
	defer close(messages)
	for v := range in {
		time.Sleep(time.Duration(50+rand.Intn(150)) * time.Millisecond) // "обработка"
		if v%2 == 0 {
			messages <- fmt.Sprintf("число %d — чётное", v)
		} else {
			messages <- fmt.Sprintf("число %d — нечётное", v)
		}
	}
}

func main() {
	numbers := make(chan int)
	toChecker := make(chan int)
	messages := make(chan string)

	go generator(8, numbers, toChecker)
	go parityChecker(toChecker, messages)

	// Пока хотя бы один канал открыт — слушаем оба.
	for numbers != nil || messages != nil {
		select {
		case v, ok := <-numbers:
			if !ok {
				fmt.Println("[select] канал чисел закрыт")
				numbers = nil // nil-канал в select никогда не готов => ветка отключается
				continue
			}
			fmt.Printf("[select] из numbers: %d\n", v)
		case msg, ok := <-messages:
			if !ok {
				fmt.Println("[select] канал сообщений закрыт")
				messages = nil
				continue
			}
			fmt.Printf("[select] из messages: %s\n", msg)
		case <-time.After(2 * time.Second): // защита от "зависания"
			fmt.Println("[select] таймаут: данных нет 2 секунды")
			return
		}
	}
	fmt.Println("[main] оба канала закрыты, выходим")
}
