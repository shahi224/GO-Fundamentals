package main

import "fmt"

func main() {
	arr := [5]int{10, 20, 30, 40, 50}
	fmt.Println("Array:", arr)

	slice := arr[1:4]
	fmt.Println("Sliced:", slice)

	slice = append(slice, 60, 70)
	fmt.Println("After append:", slice)

	index := 0
	slice = append(slice[:index], slice[index+1:]...)
	fmt.Println("After deleteing:", slice)

}
