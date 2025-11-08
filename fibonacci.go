package main

import "fmt"

func main() {
	var n int
	fmt.Println("Enter how many Fibonacci numbers to print: ")
	if _, err := fmt.Scanln(&n); err != nil || n <= 0 {
		fmt.Println("Invalid input, enter positive integer")
		return
	}

	a, b := 0, 1
	for i := 0; i < n; i++ {
		fmt.Printf("%d ", a)
		a, b = b, a+b
	}
	fmt.Println()
}
