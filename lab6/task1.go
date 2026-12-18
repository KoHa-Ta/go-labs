// Задание 1. Создание и запуск горутин.
// Три независимые функции выполняются параллельно, каждая в своей горутине.
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// 1) Расчёт факториала (шаг за шагом, с задержкой).
func factorial(n int, wg *sync.WaitGroup) {
	defer wg.Done() // сообщаем WaitGroup, что горутина завершилась
	fmt.Println("[факториал] старт")
	result := uint64(1)
	for i := 1; i <= n; i++ {
		result *= uint64(i)
		fmt.Printf("[факториал] %d! = %d\n", i, result)
		time.Sleep(150 * time.Millisecond) // имитация долгой работы
	}
	fmt.Printf("[факториал] ИТОГ: %d! = %d\n", n, result)
}

// 2) Генерация случайных чисел.
func randomNumbers(count int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("[random] старт")
	for i := 1; i <= count; i++ {
		fmt.Printf("[random] число #%d = %d\n", i, rand.Intn(100))
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println("[random] ИТОГ: генерация завершена")
}

// 3) Сумма числового ряда: 1/1² + 1/2² + ... + 1/n² (стремится к π²/6).
func seriesSum(n int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("[ряд] старт")
	sum := 0.0
	for k := 1; k <= n; k++ {
		sum += 1.0 / float64(k*k)
		fmt.Printf("[ряд] k=%d, сумма=%.6f\n", k, sum)
		time.Sleep(120 * time.Millisecond)
	}
	fmt.Printf("[ряд] ИТОГ: сумма = %.6f\n", sum)
}

func main() {
	start := time.Now()
	var wg sync.WaitGroup

	wg.Add(3) // ждём три горутины
	go factorial(8, &wg)
	go randomNumbers(6, &wg)
	go seriesSum(10, &wg)

	fmt.Println("[main] все горутины запущены, ждём завершения...")
	wg.Wait() // main блокируется, пока счётчик WaitGroup не станет 0

	// Если бы работали последовательно: 8*150 + 6*200 + 10*120 = 3600 мс.
	fmt.Printf("[main] всё готово за %v (последовательно было бы ~3.6s)\n", time.Since(start).Round(time.Millisecond))
}
