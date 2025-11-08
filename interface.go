package main

import "fmt"

type Animal interface {
	Speak() string
}

type Dog struct{}

type Cat struct{}

func (d Dog) Speak() string {
	return "woof"
}

func (c Cat) Speak() string {
	return "Meow"
}

func main() {
	var a Animal

	a = Dog{} // Dog implements Speak()
	fmt.Println(a.Speak())

	a = Cat{} // Cat implements Speak()
	fmt.Println(a.Speak())
}
