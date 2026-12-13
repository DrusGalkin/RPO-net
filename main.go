package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ftp-lab/client"

	"github.com/jlaffaye/ftp"
)

func main() {
	fmt.Println("FTP-клиент. Передача данных выполняется в пассивном режиме (PASV).")
	fmt.Println("Доступны команды: connect, login, list, get, put, quit.")
	fmt.Println("Пример: connect test.rebex.net:21")

	c := client.New()
	defer c.Close()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("ftp> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Printf("\nОшибка чтения ввода: %v\n", err)
			} else {
				fmt.Println()
			}
			return
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		command := strings.ToLower(fields[0])
		args := fields[1:]

		switch command {
		case "connect":
			runConnect(c, args)
		case "login":
			runLogin(c, args)
		case "list":
			runList(c, args)
		case "get":
			runGet(c, args)
		case "put":
			runPut(c, args)
		case "quit":
			runQuit(c)
			return
		default:
			fmt.Println("Неизвестная команда. Доступны: connect, login, list, get, put, quit.")
		}
	}
}

func runConnect(c *client.Client, args []string) {
	if len(args) != 1 {
		fmt.Println("Использование: connect <host:port>")
		return
	}

	
	if err := c.Connect(args[0]); err != nil {
		fmt.Println("Не удалось подключиться к серверу. Проверьте адрес и доступ к сети.")
		fmt.Printf("Детали: %v\n", err)
		return
	}

	fmt.Printf("Соединение установлено: %s\n", c.Addr())
	fmt.Println("Выполните login <user> <pass>.")
}

func runLogin(c *client.Client, args []string) {
	if len(args) != 2 {
		fmt.Println("Использование: login <user> <pass>")
		return
	}
	if !connected(c) {
		return
	}

	if err := c.Login(args[0], args[1]); err != nil {
		fmt.Println("Ошибка авторизации. Проверьте логин и пароль.")
		fmt.Printf("Детали: %v\n", err)
		return
	}

	fmt.Println("Авторизация выполнена.")
}

func runList(c *client.Client, args []string) {
	if len(args) != 0 {
		fmt.Println("Использование: list")
		return
	}
	if !loggedIn(c) {
		return
	}

	entries, err := c.List()
	if err != nil {
		fmt.Println("Не удалось получить список файлов. Проверьте соединение и права доступа.")
		fmt.Printf("Детали: %v\n", err)
		return
	}

	if len(entries) == 0 {
		fmt.Println("Каталог пуст.")
		return
	}

	fmt.Printf("%-5s %12s  %-16s  %s\n", "ТИП", "РАЗМЕР", "ИЗМЕНЁН", "ИМЯ")
	fmt.Println(strings.Repeat("-", 58))
	for _, entry := range entries {
		fmt.Printf("%-5s %12d  %-16s  %s\n",
			entryType(entry),
			entry.Size,
			entry.Time.Format("02.01.2006 15:04"),
			entry.Name,
		)
	}
	fmt.Printf("Всего: %d\n", len(entries))
}

func runGet(c *client.Client, args []string) {
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Использование: get <remote> [local]")
		return
	}
	if !loggedIn(c) {
		return
	}

	remote := args[0]
	local := filepath.Base(remote)
	if len(args) == 2 {
		local = args[1]
	}

	if err := c.Download(remote, local); err != nil {
		if errors.Is(err, os.ErrNotExist) || isPermission(err) {
			fmt.Println("Не удалось создать локальный файл. Проверьте путь и права доступа.")
			fmt.Printf("Детали: %v\n", err)
			return
		}
		fmt.Println("Не удалось скачать файл. Проверьте путь и права доступа.")
		fmt.Printf("Детали: %v\n", err)
		return
	}

	fmt.Printf("Файл скачан: %s -> %s\n", remote, local)
}

func runPut(c *client.Client, args []string) {
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Использование: put <local> [remote]")
		return
	}
	if !loggedIn(c) {
		return
	}

	local := args[0]
	remote := filepath.Base(local)
	if len(args) == 2 {
		remote = args[1]
	}

	if err := c.Upload(local, remote); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("Локальный файл не найден. Проверьте путь.")
			fmt.Printf("Детали: %v\n", err)
			return
		}
		fmt.Println("Не удалось загрузить файл. Проверьте права записи на сервере.")
		fmt.Printf("Детали: %v\n", err)
		return
	}

	fmt.Printf("Файл загружен: %s -> %s\n", local, remote)
}

func runQuit(c *client.Client) {
	if err := c.Close(); err != nil {
		fmt.Printf("Сеанс завершён, но сервер вернул ошибку при закрытии: %v\n", err)
		return
	}
	fmt.Println("Соединение закрыто. Работа завершена.")
}


func connected(c *client.Client) bool {
	if c.Addr() == "" {
		fmt.Println("Нет соединения. Выполните connect <host:port>.")
		return false
	}
	return true
}

func loggedIn(c *client.Client) bool {
	if !connected(c) {
		return false
	}
	if !c.LoggedIn() {
		fmt.Println("Нужна авторизация. Выполните login <user> <pass>.")
		return false
	}
	return true
}

func entryType(entry *ftp.Entry) string {
	switch entry.Type {
	case ftp.EntryTypeFolder:
		return "DIR"
	case ftp.EntryTypeLink:
		return "LINK"
	default:
		return "FILE"
	}
}

func isPermission(err error) bool {
	return errors.Is(err, os.ErrPermission)
}
