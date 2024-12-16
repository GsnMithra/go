package main

import (
	"encoding/json"
	"net/http"
)

type ResponseMessage struct {
	Message string `json:"message"`
}

func Root(w http.ResponseWriter, req *http.Request) {
	msg := ResponseMessage{
		Message: "Hello Golang!",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(msg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
