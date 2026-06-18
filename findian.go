package main

import (
	"fmt"
	"strings"
)

func main() {
	var input string
	fmt.Print("Write the word to analize: ")
	fmt.Scan(&input)

	// NOTE: Parse the input to a string with lowercase for easier analysis
	text := strings.ToLower(input)

	if strings.HasPrefix(text, "i") && strings.Contains(text, "a") && strings.HasSuffix(text, "n") {
		fmt.Println("Found!")
	} else {
		fmt.Println("Not Found!")
	}
}
