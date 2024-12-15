package main

import (
	"fmt"
)

func main() {
	// infinite
	// for {
	// 	fmt.Println("tambdi chambdi!")
	// }

	x := 10
	for x > 0 {
		fmt.Println(x)
		x -= 1
	}

	for i := 1; i <= 10; i += 1 {
		fmt.Println(i)
	}

	N := 10
	for a := range N {
		fmt.Println(a)
	}
}
