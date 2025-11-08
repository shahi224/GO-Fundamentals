package main

import "fmt"

func Operation(a, b int) (int, int, int, float64) {
	sum := a + b
	diff := a - b
	prod := a * b
	quot := float64(a) / float64(b)
	return sum, diff, prod, quot
}

func main() {
	s, d, p, q := Operation(10, 5)
	fmt.Println("Sum:", s)
	fmt.Println("diff:", d)
	fmt.Println("prod:", p)
	fmt.Println("quot:", q)

}
