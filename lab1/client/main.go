package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	address := os.Getenv("TCP_ADDR")
	if address == "" {
		address = "127.0.0.1:9000"
	}
	message := strings.Join(os.Args[1:], " ")
	if message == "" {
		message = "Hello from client"
	}
	c, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err = fmt.Fprintln(c, message); err != nil {
		log.Fatal(err)
	}
	response, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(response)
}
