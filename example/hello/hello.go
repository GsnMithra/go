package main

import (
	"example/greetings"
	"fmt"
	"log"
)

func main() {
	// var name string
	// fmt.Printf("Enter your name: ")
	// fmt.Scanf("%v", &name)

	names := []string{
		"Mithra",
		"Gsn",
		"Rama",
	}

	messages, err := greetings.Hellos(names)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(messages)
}
