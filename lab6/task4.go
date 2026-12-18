// Задание 4. Мьютексы и гонка данных.
// Запуск:  go run task4.go          — сравнение без мьютекса и с мьютексом
//          go run -race task4.go    — детектор гонок покажет DATA RACE в первом прогоне
package main

import (
	"fmt"
	"runtime"
	"sync"
)

const (
	goroutines = 100
	increments = 200
)

// increment — "увеличить на 1" разложено на три шага: прочитать -> прибавить -> записать.
// runtime.Gosched() между чтением и записью отдаёт процессор другой горутине.
// Так гонка проявляется стабильно (на коротких циклах она может "не сработать" случайно).
func increment(counter *int) {
	tmp := *counter
	runtime.Gosched()
	*counter = tmp + 1
}

func runCounter(useMutex bool) int {
	var (
		counter int
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < increments; i++ {
				if useMutex {
					mu.Lock() // входим в критическую секцию: сюда пускают по одной горутине
					increment(&counter)
					mu.Unlock() // выходим
				} else {
					increment(&counter) // НЕ атомарно: горутины читают одно и то же значение и затирают друг друга
				}
			}
		}()
	}
	wg.Wait()
	return counter
}

func main() {
	expected := goroutines * increments
	fmt.Printf("Ожидаемое значение: %d\n\n", expected)

	for i := 1; i <= 3; i++ {
		fmt.Printf("Без мьютекса, прогон %d: %d\n", i, runCounter(false))
	}
	fmt.Println()
	for i := 1; i <= 3; i++ {
		fmt.Printf("С мьютексом,  прогон %d: %d\n", i, runCounter(true))
	}
}
