// Package client оборачивает github.com/jlaffaye/ftp и предоставляет
// операции подключения, авторизации, просмотра и передачи файлов.
package client

import (
	"io"
	"os"
	"time"

	"github.com/jlaffaye/ftp"
)

// Client — подключение к FTP-серверу.
type Client struct {
	conn *ftp.ServerConn
}

// Dial открывает управляющее соединение с FTP-сервером.
// Передача данных выполняется в пассивном режиме (PASV) средствами библиотеки.
func Dial(addr string) (*Client, error) {
	conn, err := ftp.Dial(addr, ftp.DialWithTimeout(10*time.Second))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

// Login выполняет авторизацию на сервере.
func (c *Client) Login(user, pass string) error {
	return c.conn.Login(user, pass)
}

// List возвращает содержимое текущего каталога сервера.
func (c *Client) List() ([]string, error) {
	entries, err := c.conn.List("")
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name
		if entry.Type == ftp.EntryTypeFolder {
			name += "/"
		}
		names = append(names, name)
	}
	return names, nil
}

// Download скачивает удалённый файл в локальный.
func (c *Client) Download(remote, local string) error {
	rc, err := c.conn.Retr(remote)
	if err != nil {
		return err
	}
	defer rc.Close()

	f, err := os.Create(local)
	if err != nil {
		return err
	}

	if _, err := io.Copy(f, rc); err != nil {
		f.Close()
		os.Remove(local)
		return err
	}
	return f.Close()
}

// Upload загружает локальный файл на сервер.
func (c *Client) Upload(local, remote string) error {
	f, err := os.Open(local)
	if err != nil {
		return err
	}
	defer f.Close()

	return c.conn.Stor(remote, f)
}

// Close завершает FTP-сессию.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	err := c.conn.Quit()
	c.conn = nil
	return err
}
