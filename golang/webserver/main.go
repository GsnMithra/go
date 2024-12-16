package main

import (
	"fmt"
	"net/http"
)

func main() {
	port := 8888

	http.HandleFunc("/", Root)

	fmt.Println("Server running on port: ", port)
	http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}
