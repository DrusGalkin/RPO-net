package client

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jlaffaye/ftp"
)

const dialTimeout = 10 * time.Second

var (
	ErrLocalNotFound = errors.New("локальный файл не найден")
	ErrLocalCreate   = errors.New("не удалось создать локальный файл")
)

type Client struct {
	conn *ftp.ServerConn
}

func Dial(addr string) (*Client, error) {
	conn, err := ftp.Dial(addr, ftp.DialWithTimeout(dialTimeout))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

func (c *Client) Login(user, password string) error {
	return c.conn.Login(user, password)
}

func (c *Client) List() ([]*ftp.Entry, error) {
	return c.conn.List("")
}

func (c *Client) Download(remote, local string) error {
	r, err := c.conn.Retr(remote)
	if err != nil {
		return fmt.Errorf("получение файла: %w", err)
	}
	defer r.Close()

	f, err := os.Create(local)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrLocalCreate, err)
	}

	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		os.Remove(local)
		return fmt.Errorf("запись файла: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(local)
		return fmt.Errorf("запись файла: %w", err)
	}
	return nil
}

func (c *Client) Upload(local, remote string) error {
	f, err := os.Open(local)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: %v", ErrLocalNotFound, err)
		}
		return fmt.Errorf("открытие локального файла: %w", err)
	}
	defer f.Close()

	if err := c.conn.Stor(remote, f); err != nil {
		return fmt.Errorf("загрузка файла: %w", err)
	}
	return nil
}

func (c *Client) Quit() error {
	if c.conn == nil {
		return nil
	}
	err := c.conn.Quit()
	c.conn = nil
	return err
}
