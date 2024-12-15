package main

import (
	"bufio"
	"fmt"
	"os"
)

func countLinesFile(filename string) (int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return -1, err
	}
	scanner := bufio.NewScanner(f)
	cnt := 0
	for scanner.Scan() {
		cnt += 1
	}

	return cnt, nil
}

func main() {
	filename := os.Args[1]
	count, err := countLinesFile(filename)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(count)
}
