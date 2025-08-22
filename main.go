package main

import (
	"fmt"
)

type Person struct {
	name string
	age  int
	city string
}

type Book struct {
	author string
	page   int
	title  string
}

type Anonymus struct {
	string
	int
	float64
}

func (person Person) greet() {
	fmt.Println("Good morning", person.name)
}

func main() {
	var person = Person{"Enzo", 12, "Dar es Salaam"}
	fmt.Println(person)
	person.greet()

	var book Book
	book.author = "DH.Lawrence"
	book.page = 235
	book.title = "Lady Chartley"

	fmt.Println(book.author, book.page, book.title)
	fmt.Println(book)

	data := Anonymus{"Crystal", 35, 0.78}
	fmt.Println(data)
	fmt.Println(data.string)
	fmt.Println(data.int, data.float64)

}
