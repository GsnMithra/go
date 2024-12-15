package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	x, err := strconv.ParseInt(os.Args[1], 10, 64)
	if err != nil {
		fmt.Println(err)
	}
	y, err := strconv.ParseInt(os.Args[2], 10, 64)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(x + y)

	rest := os.Args[3:]

	// hashmap in go
	cnt := make(map[string]int)
	for _, arg := range rest {
		cnt[arg] += 1
	}

	for key, value := range cnt {
		fmt.Println(key, value)
	}
}
