package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultURL = "http://127.0.0.1:8080/echo"
	defaultMsg = "Привет, сокеты!"
)

func main() {
	url := flag.String("url", defaultURL, "URL сервера")
	msg := flag.String("msg", defaultMsg, "сообщение для отправки")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут запроса")
	flag.Parse()

	req, err := http.NewRequest(http.MethodPost, *url, strings.NewReader(*msg))
	if err != nil {
		log.Fatalf("запрос: %v", err)
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")

	client := &http.Client{Timeout: *timeout}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("подключение к %s: %v", *url, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		log.Fatalf("чтение ответа: %v", err)
	}

	fmt.Printf("HTTP %s\n", resp.Status)
	fmt.Println(strings.TrimSpace(string(body)))

	if resp.StatusCode >= http.StatusBadRequest {
		os.Exit(1)
	}
}
