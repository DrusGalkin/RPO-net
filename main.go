package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"ftp-lab/client"
)

// session — операции FTP, которые нужны интерактивному интерфейсу.
type session interface {
	Login(user, pass string) error
	List() ([]string, error)
	Download(remote, local string) error
	Upload(local, remote string) error
	Close() error
}

type dialFunc func(addr string) (session, error)

type app struct {
	in   io.Reader
	out  io.Writer
	dial dialFunc
	sess session
}

func main() {
	a := &app{
		in:   os.Stdin,
		out:  os.Stdout,
		dial: func(addr string) (session, error) { return client.Dial(addr) },
	}
	if err := a.run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (a *app) run() error {
	sc := bufio.NewScanner(a.in)
	fmt.Fprintln(a.out, "FTP-клиент. Доступны команды: connect, login, list, get, put, quit.")
	defer a.close()

	for {
		fmt.Fprint(a.out, "ftp> ")
		if !sc.Scan() {
			fmt.Fprintln(a.out)
			return sc.Err()
		}

		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		cmd, args := strings.ToLower(fields[0]), fields[1:]

		switch cmd {
		case "connect":
			a.connect(args)
		case "login":
			a.login(args)
		case "list":
			a.list(args)
		case "get":
			a.get(args)
		case "put":
			a.put(args)
		case "quit":
			fmt.Fprintln(a.out, "Соединение закрыто.")
			return nil
		default:
			fmt.Fprintln(a.out, "Неизвестная команда. Доступны: connect, login, list, get, put, quit.")
		}
	}
}

func (a *app) connect(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(a.out, "Использование: connect <host:port>")
		return
	}

	a.close()
	s, err := a.dial(args[0])
	if err != nil {
		fmt.Fprintln(a.out, "Не удалось подключиться к серверу. Проверьте адрес и доступ к сети.")
		return
	}

	a.sess = s
	fmt.Fprintf(a.out, "Подключено к %s. Выполните login <user> <pass>.\n", args[0])
}

func (a *app) login(args []string) {
	if len(args) != 2 {
		fmt.Fprintln(a.out, "Использование: login <user> <pass>")
		return
	}
	if a.sess == nil {
		fmt.Fprintln(a.out, noConnection)
		return
	}

	if err := a.sess.Login(args[0], args[1]); err != nil {
		fmt.Fprintln(a.out, "Ошибка авторизации. Проверьте логин и пароль.")
		return
	}
	fmt.Fprintln(a.out, "Авторизация выполнена.")
}

func (a *app) list(args []string) {
	if len(args) != 0 {
		fmt.Fprintln(a.out, "Использование: list")
		return
	}
	if a.sess == nil {
		fmt.Fprintln(a.out, noConnection)
		return
	}

	names, err := a.sess.List()
	if err != nil {
		fmt.Fprintln(a.out, "Не удалось получить список файлов. Проверьте соединение и права доступа.")
		return
	}
	if len(names) == 0 {
		fmt.Fprintln(a.out, "Каталог пуст.")
		return
	}
	for _, name := range names {
		fmt.Fprintln(a.out, name)
	}
}

func (a *app) get(args []string) {
	if len(args) < 1 || len(args) > 2 {
		fmt.Fprintln(a.out, "Использование: get <remote> [local]")
		return
	}
	if a.sess == nil {
		fmt.Fprintln(a.out, noConnection)
		return
	}

	remote := args[0]
	local := path.Base(remote)
	if len(args) == 2 {
		local = args[1]
	}

	if err := a.sess.Download(remote, local); err != nil {
		fmt.Fprintln(a.out, "Не удалось скачать файл. Проверьте путь и права доступа.")
		return
	}
	fmt.Fprintf(a.out, "Файл сохранён: %s\n", local)
}

func (a *app) put(args []string) {
	if len(args) < 1 || len(args) > 2 {
		fmt.Fprintln(a.out, "Использование: put <local> [remote]")
		return
	}
	if a.sess == nil {
		fmt.Fprintln(a.out, noConnection)
		return
	}

	local := args[0]
	remote := filepath.Base(local)
	if len(args) == 2 {
		remote = args[1]
	}

	if _, err := os.Stat(local); err != nil {
		fmt.Fprintln(a.out, "Локальный файл не найден. Проверьте путь.")
		return
	}

	if err := a.sess.Upload(local, remote); err != nil {
		fmt.Fprintln(a.out, "Не удалось загрузить файл. Проверьте права записи на сервере.")
		return
	}
	fmt.Fprintf(a.out, "Файл загружен: %s -> %s\n", local, remote)
}

func (a *app) close() {
	if a.sess != nil {
		_ = a.sess.Close()
		a.sess = nil
	}
}

const noConnection = "Нет соединения. Выполните connect <host:port>."
