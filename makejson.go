package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter name: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		fmt.Errorf("Error: %v", err)
		return
	}
	name = strings.TrimSpace(name)

	fmt.Print("Enter address: ")
	address, err := reader.ReadString('\n')
	if err != nil {
		fmt.Errorf("Error: %v", err)
		return
	}
	address = strings.TrimSpace(address)

	person := map[string]string{
		"name":    name,
		"address": address,
	}

	jsonData, err := json.Marshal(person)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(string(jsonData))
}
