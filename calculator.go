package main

import "fmt"

func main() {
	var a, b float64
	var op string

	fmt.Print("Enter first number: ")
	if _, err := fmt.Scanln(&a); err != nil {
		fmt.Println("Invalid input")
		return
	}

	fmt.Print("Enter second number: ")
	if _, err := fmt.Scanln(&b); err != nil {
		fmt.Println("Invalid input")
		return
	}
	fmt.Print("Enter operator (+ - * /): ")
	if _, err := fmt.Scanln(&op); err != nil {
		fmt.Println("Invalid input")
		return
	}

	switch op {
	case "+":
		fmt.Printf("%.2f + %.2f = %.2f\n", a, b, a+b)
	case "-":
		fmt.Printf("%.2f - %.2f = %.2f\n", a, b, a-b)
	case "*":
		fmt.Printf("%.2f * %.2f = %.2f", a, b, a*b)
	case "/":
		if b == 0 {
			fmt.Println("Error: devision by zero")
		} else {
			fmt.Printf("%.2f / %.2f = %.2f\n", a, b, a/b)
		}
	default:
		fmt.Println("unknown operator")
	}
}
