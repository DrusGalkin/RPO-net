package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"ftp-lab/client"
)

func main() {
	var c client.Client
	defer c.Close()
	in := bufio.NewScanner(os.Stdin)
	usage := map[string]string{
		"connect": "connect <host:port>",
		"login":   "login <user> <pass>",
		"list":    "list",
		"get":     "get <remote> [local]",
		"put":     "put <local> [remote]",
		"quit":    "quit",
	}
	for {
		fmt.Print("ftp> ")
		if !in.Scan() {
			break
		}
		a := strings.Fields(in.Text())
		if len(a) == 0 {
			continue
		}
		cmd := strings.ToLower(a[0])
		hint, ok := usage[cmd]
		if !ok {
			fmt.Println("Неизвестная команда. Доступны connect, login, list, get, put, quit.")
			continue
		}
		if (cmd == "get" || cmd == "put") && len(a) == 2 {
			a = append(a, "")
		}
		if len(a) != len(strings.Fields(hint)) {
			fmt.Println("Использование:", hint)
			continue
		}
		var err error
		switch cmd {
		case "connect":
			err = c.Connect(a[1])
		case "login":
			err = c.Login(a[1], a[2])
		case "list":
			err = c.List()
		case "get":
			err = c.Get(a[1], a[2])
		case "put":
			err = c.Put(a[1], a[2])
		case "quit":
			return
		}
		if err != nil {
			fmt.Println(err)
		} else if cmd != "list" {
			fmt.Println("Готово.")
		}
	}
	if err := in.Err(); err != nil {
		fmt.Println("Ошибка ввода.", err)
	}
}
