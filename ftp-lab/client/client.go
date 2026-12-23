package client

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/jlaffaye/ftp"
)

type Client struct {
	conn   *ftp.ServerConn
	logged bool
}

func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Quit()
		c.conn = nil
		c.logged = false
	}
}

func (c *Client) Connect(addr string) error {
	conn, err := ftp.Dial(addr, ftp.DialWithTimeout(5*time.Second), ftp.DialWithDisabledEPSV(true))
	if err != nil {
		return fmt.Errorf("Не удалось подключиться к серверу. Проверьте адрес и сеть. %w", err)
	}
	c.Close()
	c.conn = conn
	return nil
}

func (c *Client) Login(user, pass string) error {
	if c.conn == nil {
		return errors.New("Нет соединения. Выполните connect <host:port>.")
	}
	err := c.conn.Login(user, pass)
	c.logged = err == nil
	if err != nil {
		return errors.New("Ошибка авторизации. Проверьте логин и пароль.")
	}
	return nil
}

func (c *Client) ready() error {
	if c.conn == nil {
		return errors.New("Нет соединения. Выполните connect <host:port>.")
	}
	if !c.logged {
		return errors.New("Сначала выполните login <user> <pass>.")
	}
	return nil
}

func (c *Client) List() error {
	if err := c.ready(); err != nil {
		return err
	}
	files, err := c.conn.List("")
	if err != nil {
		return fmt.Errorf("Не удалось получить список файлов. %w", err)
	}
	if len(files) == 0 {
		fmt.Println("Каталог пуст.")
	}
	for _, f := range files {
		fmt.Println(f.Name)
	}
	return nil
}

func (c *Client) Get(remote, local string) error {
	if err := c.ready(); err != nil {
		return err
	}
	if local == "" {
		local = filepath.Base(path.Base(remote))
	}
	f, err := os.CreateTemp(filepath.Dir(local), ".ftp-*")
	if err != nil {
		return fmt.Errorf("Не удалось создать локальный файл. %w", err)
	}
	defer os.Remove(f.Name())
	r, err := c.conn.Retr(remote)
	if err != nil {
		f.Close()
		return errors.New("Не удалось скачать файл. Проверьте путь и права доступа.")
	}
	_, copyErr := io.Copy(f, r)
	if err = errors.Join(copyErr, r.Close(), f.Close()); err != nil {
		return fmt.Errorf("Ошибка скачивания. %w", err)
	}
	if err = os.Rename(f.Name(), local); err != nil {
		return fmt.Errorf("Не удалось сохранить файл. %w", err)
	}
	return nil
}

func (c *Client) Put(local, remote string) error {
	if err := c.ready(); err != nil {
		return err
	}
	if remote == "" {
		remote = filepath.Base(local)
	}
	f, err := os.Open(local)
	if os.IsNotExist(err) {
		return errors.New("Локальный файл не найден. Проверьте путь.")
	}
	if err != nil {
		return fmt.Errorf("Не удалось открыть файл. %w", err)
	}
	defer f.Close()
	if err = c.conn.Stor(remote, f); err != nil {
		return fmt.Errorf("Не удалось загрузить файл. Проверьте права записи на сервере. %w", err)
	}
	return nil
}
