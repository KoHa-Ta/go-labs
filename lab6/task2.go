// Задание 2. Каналы: генератор чисел Фибоначчи -> потребитель.
package main

import "fmt"

// Производитель: отправляет первые n чисел Фибоначчи в канал.
func producer(n int, ch chan<- int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		fmt.Printf("  [producer] отправляю %d\n", a)
		ch <- a // блокируется, пока потребитель не прочитает (канал небуферизованный)
		a, b = b, a+b
	}
	// ВАЖНО: закрываем канал — сигнал "данных больше не будет".
	close(ch)
	fmt.Println("  [producer] канал закрыт")
}

// Потребитель: читает, пока канал не закрыт.
func consumer(ch <-chan int, done chan<- struct{}) {
	// range по каналу читает значения и ЗАВЕРШАЕТСЯ, когда канал закрыт и пуст.
	// Без close() цикл вечно ждал бы новых значений => fatal error: all goroutines are asleep - deadlock!
	for v := range ch {
		fmt.Printf("[consumer] получил %d\n", v)
	}
	fmt.Println("[consumer] канал закрыт, чтение закончено")
	done <- struct{}{}
}

func main() {
	ch := make(chan int)
	done := make(chan struct{})

	go producer(10, ch)
	go consumer(ch, done)

	<-done // ждём, пока потребитель закончит

	// Чтение из закрытого канала НЕ блокируется: возвращается нулевое значение и ok == false.
	v, ok := <-ch
	fmt.Printf("Чтение из закрытого канала: v=%d, ok=%v\n", v, ok)

	// Запись в закрытый канал вызвала бы panic: send on closed channel.
}
