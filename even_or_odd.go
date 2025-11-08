package main

import "fmt"

func main() {
	var n int

	fmt.Print("Enter a number: ")
	_, err := fmt.Scanln(&n)
	if err != nil {
		fmt.Println("Invalid input")
		return
	}

	if n%2 == 0 {
		fmt.Printf("%d is even\n", n)
	} else {
		fmt.Printf("%d is odd\n", n)
	}
}
