package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Response struct {
	Message string
}

func main() {
	url := "https://flowsy-api-service.onrender.com"
	response, err := http.Get(url)
	if err != nil {
		fmt.Println(err)
	}
	data, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		fmt.Println(err)
	}

	var res Response
	json.Unmarshal([]byte(data), &res)
	fmt.Println(res.Message)
}
