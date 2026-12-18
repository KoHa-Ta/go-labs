// Задание 6. Пул воркеров: чтение строк из файла и их реверсирование.
// Запуск: go run task6.go -workers 4 -in input.txt -out output.txt
// Без -out результат печатается в консоль.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

type Job struct {
	Index int
	Line  string
}

type Result struct {
	Index    int
	WorkerID int
	Original string
	Reversed string
}

// Реверс строки по рунам (чтобы корректно работала кириллица).
func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs { // воркеры "соревнуются" за задачи из общего канала
		time.Sleep(100 * time.Millisecond) // имитация тяжёлой обработки
		results <- Result{Index: job.Index, WorkerID: id, Original: job.Line, Reversed: reverse(job.Line)}
	}
}

func main() {
	workers := flag.Int("workers", 3, "количество воркеров")
	inPath := flag.String("in", "input.txt", "входной файл")
	outPath := flag.String("out", "", "выходной файл (пусто = консоль)")
	flag.Parse()

	if *workers < 1 {
		fmt.Println("количество воркеров должно быть >= 1")
		os.Exit(1)
	}

	file, err := os.Open(*inPath)
	if err != nil {
		fmt.Println("ошибка открытия файла:", err)
		os.Exit(1)
	}
	defer file.Close()

	jobs := make(chan Job)
	results := make(chan Result)

	// Запускаем пул.
	var wg sync.WaitGroup
	for id := 1; id <= *workers; id++ {
		wg.Add(1)
		go worker(id, jobs, results, &wg)
	}

	// Раздача задач: читаем файл и кладём строки в канал jobs.
	go func() {
		scanner := bufio.NewScanner(file)
		i := 0
		for scanner.Scan() {
			jobs <- Job{Index: i, Line: scanner.Text()}
			i++
		}
		close(jobs) // задач больше нет -> воркеры выйдут из range
	}()

	// Когда все воркеры закончили — закрываем канал результатов.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Сбор результатов (приходят в произвольном порядке).
	start := time.Now()
	var all []Result
	for r := range results {
		all = append(all, r)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Index < all[j].Index }) // восстанавливаем порядок

	// Вывод.
	out := os.Stdout
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			fmt.Println("ошибка создания файла:", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}
	w := bufio.NewWriter(out)
	for _, r := range all {
		fmt.Fprintf(w, "[воркер %d] %q -> %q\n", r.WorkerID, r.Original, r.Reversed)
	}
	w.Flush()
	fmt.Printf("Обработано строк: %d, воркеров: %d, время: %v\n", len(all), *workers, time.Since(start).Round(time.Millisecond))
}
