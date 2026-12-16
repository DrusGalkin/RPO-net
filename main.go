package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/jlaffaye/ftp"

	"ftp-lab/client"
)

const prompt = "ftp> "

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var (
		conn     *client.Client
		loggedIn bool
	)

	for {
		fmt.Print(prompt)
		if !in.Scan() {
			if conn != nil {
				_ = conn.Quit()
			}
			fmt.Println()
			return
		}

		args := strings.Fields(in.Text())
		if len(args) == 0 {
			continue
		}

		cmd := strings.ToLower(args[0])
		args = args[1:]

		switch cmd {
		case "quit":
			if conn != nil {
				if err := conn.Quit(); err != nil {
					fmt.Println("Не удалось корректно закрыть соединение.")
				} else {
					fmt.Println("Соединение закрыто.")
				}
				conn = nil
				loggedIn = false
			}
			return

		case "connect":
			if len(args) != 1 {
				fmt.Println("Использование: connect <host:port>")
				continue
			}

			if conn != nil {
				_ = conn.Quit()
				conn = nil
				loggedIn = false
			}

			c, err := client.Dial(args[0])
			if err != nil {
				fmt.Println("Не удалось подключиться к серверу. Проверьте адрес и доступ к сети.")
				continue
			}
			conn = c
			fmt.Printf("Соединение установлено с %s.\n", args[0])

		case "login":
			if len(args) != 2 {
				fmt.Println("Использование: login <user> <pass>")
				continue
			}
			if conn == nil {
				fmt.Println("Нет соединения. Выполните connect <host:port>.")
				continue
			}

			if err := conn.Login(args[0], args[1]); err != nil {
				loggedIn = false
				fmt.Println("Ошибка авторизации. Проверьте логин и пароль.")
				continue
			}
			loggedIn = true
			fmt.Println("Авторизация выполнена.")

		case "list":
			if conn == nil {
				fmt.Println("Нет соединения. Выполните connect <host:port>.")
				continue
			}
			if !loggedIn {
				fmt.Println("Требуется авторизация. Выполните login <user> <pass>.")
				continue
			}

			entries, err := conn.List()
			if err != nil {
				fmt.Println("Не удалось получить список файлов. Проверьте соединение и права доступа.")
				continue
			}
			printEntries(entries)

		case "get":
			if len(args) < 1 || len(args) > 2 {
				fmt.Println("Использование: get <remote> [local]")
				continue
			}
			if conn == nil {
				fmt.Println("Нет соединения. Выполните connect <host:port>.")
				continue
			}
			if !loggedIn {
				fmt.Println("Требуется авторизация. Выполните login <user> <pass>.")
				continue
			}

			remote := args[0]
			local := path.Base(strings.TrimRight(remote, "/"))
			if len(args) == 2 {
				local = args[1]
			}

			if err := conn.Download(remote, local); err != nil {
				if errors.Is(err, client.ErrLocalCreate) {
					fmt.Println("Не удалось создать локальный файл. Проверьте путь и права доступа.")
				} else {
					fmt.Println("Не удалось скачать файл. Проверьте путь и права доступа.")
				}
				continue
			}
			fmt.Printf("Файл скачан: %s.\n", local)

		case "put":
			if len(args) < 1 || len(args) > 2 {
				fmt.Println("Использование: put <local> [remote]")
				continue
			}
			if conn == nil {
				fmt.Println("Нет соединения. Выполните connect <host:port>.")
				continue
			}
			if !loggedIn {
				fmt.Println("Требуется авторизация. Выполните login <user> <pass>.")
				continue
			}

			local := args[0]
			remote := filepath.Base(local)
			if len(args) == 2 {
				remote = args[1]
			}

			if err := conn.Upload(local, remote); err != nil {
				if errors.Is(err, client.ErrLocalNotFound) {
					fmt.Println("Локальный файл не найден. Проверьте путь.")
				} else {
					fmt.Println("Не удалось загрузить файл. Проверьте права записи на сервере.")
				}
				continue
			}
			fmt.Printf("Файл загружен: %s.\n", remote)

		default:
			fmt.Println("Неизвестная команда. Доступны: connect, login, list, get, put, quit.")
		}
	}
}

func printEntries(entries []*ftp.Entry) {
	if len(entries) == 0 {
		fmt.Println("Каталог пуст.")
		return
	}

	fmt.Printf("%-4s %12s  %-16s  %s\n", "Тип", "Размер", "Изменён", "Имя")
	for _, e := range entries {
		fmt.Printf("%-4s %12d  %-16s  %s\n",
			entryType(e.Type),
			e.Size,
			e.Time.Format("2006-01-02 15:04"),
			e.Name,
		)
	}
}

func entryType(t ftp.EntryType) string {
	switch t {
	case ftp.EntryTypeFolder:
		return "dir"
	case ftp.EntryTypeLink:
		return "link"
	default:
		return "file"
	}
}
