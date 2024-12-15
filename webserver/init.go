package main

import (
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	fmt.Fprintf(w, "Hello, %s", name)
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/{name}", HelloHandler)
	r.HandleFunc("/", RootHandler)

	http.ListenAndServe(":8080", r)
}
