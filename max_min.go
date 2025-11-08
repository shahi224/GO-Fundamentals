package main

import "fmt"

func MaxAndMin(arr []int) (int, int) {
	max := arr[0]
	min := arr[0]

	for _, num := range arr {
		if num > max {
			max = num
		}
		if num < min {
			min = num
		}
	}
	return max, min
}

func main() {
	arr := []int{1, 9, 3, 4, 5, 2, 6}

	max, min := MaxAndMin(arr)
	fmt.Println("maximum:", max)
	fmt.Println("minimum:", min)

}
