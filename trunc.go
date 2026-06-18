package main

import "fmt"

func main() {
	var input float64
	fmt.Print("Give me a number to truncate:")
	_, err := fmt.Scan(&input)
	if err != nil {
		fmt.Println("Invalid input")
		return
	}

	// Converting float64 to int in Go truncates toward zero.
	fmt.Println(int(input))
}
