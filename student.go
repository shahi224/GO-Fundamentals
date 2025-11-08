package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Grade string
}

func UpdateStudent(s *Student) {
	s.Age = 20
	s.Grade = "A+"
}

func main() {
	student1 := Student{Name: "Rahul", Age: 18, Grade: "B"}
	fmt.Println("Before Upate:", student1)

	UpdateStudent(&student1)
	fmt.Println("After update:", student1)
}
