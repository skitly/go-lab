package main

import (
	"fmt"
	"math"
)

type Person struct {
	Name string
	Age  int
}

func (p Person) Info() {
	fmt.Println("Имя:", p.Name, "Возраст:", p.Age)
}

func (p *Person) Birthday() {
	p.Age = p.Age + 1
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func printAreas(shapes []Shape) {
	for _, s := range shapes {
		fmt.Printf("Площадь: %.2f\n", s.Area())
	}
}

type Stringer interface {
	String() string
}

type Book struct {
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s (%d)", b.Title, b.Author, b.Year)
}

func main() {

	p := Person{Name: "Аня", Age: 20}
	p.Info()

	p.Birthday()
	p.Info()

	p.Birthday()
	p.Info()

	c := Circle{Radius: 5}
	fmt.Printf("Площадь круга: %.2f\n", c.Area())

	r := Rectangle{Width: 4, Height: 3}

	shapes := []Shape{r, c}
	printAreas(shapes)

	b := Book{Title: "Мастер и Маргарита", Author: "Булгаков", Year: 1967}
	fmt.Println(b.String())
}
