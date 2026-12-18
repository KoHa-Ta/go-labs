// Лабораторная работа 5: структуры, методы и интерфейсы в Go.
package main

import (
	"fmt"
	"math"
)

// ---------- Задание 1 и 2: Person ----------

// Person хранит информацию о человеке.
type Person struct {
	name string
	age  int
}

// Info выводит информацию о человеке (Задание 1).
func (p Person) Info() {
	fmt.Printf("Имя: %s, возраст: %d\n", p.name, p.age)
}

// birthday увеличивает возраст на 1 год (Задание 2).
// Используется указатель, чтобы изменить исходную структуру.
func (p *Person) birthday() {
	p.age++
}

// ---------- Задание 3 и 4: Circle, Rectangle, Shape ----------

// Shape - интерфейс геометрической фигуры (Задание 4).
type Shape interface {
	Area() float64
}

// Circle - круг с радиусом radius (Задание 3).
type Circle struct {
	radius float64
}

// Area вычисляет площадь круга: pi * r^2.
func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

// Rectangle - прямоугольник.
type Rectangle struct {
	width, height float64
}

// Area вычисляет площадь прямоугольника.
func (r Rectangle) Area() float64 {
	return r.width * r.height
}

// ---------- Задание 5: функция для среза интерфейсов ----------

// PrintAreas принимает срез Shape и выводит площадь каждого объекта.
func PrintAreas(shapes []Shape) {
	for i, s := range shapes {
		fmt.Printf("Фигура %d (%T): площадь = %.2f\n", i+1, s, s.Area())
	}
}

// ---------- Задание 6: Stringer и Book ----------

// Stringer - интерфейс для строкового представления объекта.
type Stringer interface {
	String() string
}

// Book хранит информацию о книге.
type Book struct {
	title  string
	author string
	year   int
}

// String реализует интерфейс Stringer для Book.
func (b Book) String() string {
	return fmt.Sprintf("«%s», %s (%d)", b.title, b.author, b.year)
}

func main() {
	fmt.Println("=== Задание 1-2: Person ===")
	p := Person{name: "Иван", age: 20}
	p.Info()
	p.birthday()
	fmt.Print("После дня рождения: ")
	p.Info()

	fmt.Println("\n=== Задание 3: Circle ===")
	c := Circle{radius: 5}
	fmt.Printf("Площадь круга с радиусом %.1f = %.2f\n", c.radius, c.Area())

	fmt.Println("\n=== Задание 4-5: Shape ===")
	shapes := []Shape{
		Rectangle{width: 4, height: 6},
		Circle{radius: 3},
		Rectangle{width: 2.5, height: 2},
	}
	PrintAreas(shapes)

	fmt.Println("\n=== Задание 6: Stringer ===")
	var s Stringer = Book{title: "Мастер и Маргарита", author: "М. Булгаков", year: 1967}
	fmt.Println(s.String())
}
