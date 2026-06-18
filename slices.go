package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func main() {
	numbers := make([]int, 0)

	for {
		var token string
		if _, err := fmt.Scan(&token); err != nil {
			break
		}

		token = strings.Trim(token, ",")
		if token == "" {
			continue
		}

		if strings.EqualFold(token, "x") {
			break
		}

		n, err := strconv.Atoi(token)
		if err != nil {
			continue
		}

		numbers = append(numbers, n)
		sort.Ints(numbers)
		fmt.Println(numbers)
	}
}
