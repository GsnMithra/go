package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func GetURL(url string, ch chan<- string) {
	res, err := http.Get(url)
	if err != nil {
		if ch != nil {
			ch <- fmt.Sprintln(err)
		}
		fmt.Println(err)
	}

	data, err := io.ReadAll(res.Body)
	res.Body.Close()

	if err != nil {
		if ch != nil {
			ch <- fmt.Sprintln(err)
		}
		fmt.Println(err)
	}

	if ch != nil {
		ch <- fmt.Sprintf("%s\n", data)
	}
	fmt.Printf("%s\n", data)
}

func GetSequential(urls []string) {
	start := time.Now()

	for _, url := range urls {
		GetURL(url, nil)
	}

	fmt.Println("Sequential: ", time.Since(start).Seconds())
}

func GetParallelly(urls []string) {
	start := time.Now()
	ch := make(chan string)

	for _, url := range urls {
		go GetURL(url, ch)
	}

	fmt.Println(<-ch)
	fmt.Println("Parallel: ", time.Since(start).Seconds())
}

func main() {
	urls := []string{
		"https://flowsy-api-service.onrender.com",
		"https://flowsy-chatbot-service.onrender.com",
	}

	// GetSequential(urls)
	GetParallelly(urls)
}
