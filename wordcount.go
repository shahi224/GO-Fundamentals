package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "go is fun and go is powerful"

	words := strings.Fields(s)

	freq := make(map[string]int)

	for _, word := range words {
		freq[word]++
	}

	fmt.Println("Word frequency:")
	for word, count := range freq {
		fmt.Printf("%s:%d\n", word, count)
	}

}
