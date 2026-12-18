// Задание 5. Многопоточный калькулятор: клиенты <-> сервер через каналы.
package main

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Результат вычисления.
type Response struct {
	Value float64
	Err   error
}

// Запрос: операнды, операция и канал, в который сервер вернёт ответ.
type Request struct {
	A, B  float64
	Op    string
	Reply chan Response // у каждого клиента свой канал ответа
}

func calculate(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, errors.New("деление на ноль")
		}
		return a / b, nil
	}
	return 0, fmt.Errorf("неизвестная операция %q", op)
}

// Сервер: принимает запросы и КАЖДЫЙ обрабатывает в отдельной горутине,
// поэтому медленный запрос не задерживает остальные.
func server(requests <-chan Request, wg *sync.WaitGroup) {
	defer wg.Done()
	var handlers sync.WaitGroup
	for req := range requests { // работает, пока канал запросов не закрыт
		handlers.Add(1)
		go func(r Request) {
			defer handlers.Done()
			time.Sleep(time.Duration(rand.Intn(300)) * time.Millisecond) // имитация нагрузки
			v, err := calculate(r.A, r.B, r.Op)
			r.Reply <- Response{Value: v, Err: err}
		}(req)
	}
	handlers.Wait() // дожидаемся всех обработчиков перед выходом
	fmt.Println("[сервер] остановлен")
}

// Клиент: отправляет несколько запросов и ждёт ответы.
func client(id int, requests chan<- Request, wg *sync.WaitGroup) {
	defer wg.Done()
	ops := []string{"+", "-", "*", "/"}
	for i := 0; i < 3; i++ {
		req := Request{
			A:     float64(rand.Intn(20)),
			B:     float64(rand.Intn(5)), // может выпасть 0 -> проверим ошибку деления
			Op:    ops[rand.Intn(len(ops))],
			Reply: make(chan Response),
		}
		requests <- req
		resp := <-req.Reply // блокируемся до ответа
		if resp.Err != nil {
			fmt.Printf("[клиент %d] %v %s %v -> ОШИБКА: %v\n", id, req.A, req.Op, req.B, resp.Err)
		} else {
			fmt.Printf("[клиент %d] %v %s %v = %v\n", id, req.A, req.Op, req.B, resp.Value)
		}
	}
}

func main() {
	requests := make(chan Request)

	var serverWG, clientsWG sync.WaitGroup
	serverWG.Add(1)
	go server(requests, &serverWG)

	for id := 1; id <= 4; id++ {
		clientsWG.Add(1)
		go client(id, requests, &clientsWG)
	}

	clientsWG.Wait() // все клиенты закончили
	close(requests)  // сообщаем серверу: запросов больше не будет
	serverWG.Wait()
}
