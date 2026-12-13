package client

import (
	"errors"
	"io"
	"os"
	"time"

	"github.com/jlaffaye/ftp"
)

var ErrNoConnection = errors.New("нет соединения")

var ErrNotLoggedIn = errors.New("авторизация не выполнена")

type Client struct {
	conn   *ftp.ServerConn
	addr   string
	logged bool
}

func New() *Client {
	return &Client{}
}

func (c *Client) Connect(addr string) error {
	if c.conn != nil {
		_ = c.Close()
	}

	conn, err := ftp.Dial(addr,
		ftp.DialWithTimeout(10*time.Second),
		ftp.DialWithDisabledEPSV(true),
	)
	if err != nil {
		c.addr = ""
		c.logged = false
		return err
	}
	c.conn = conn
	c.addr = addr
	c.logged = false
	return nil
}

func (c *Client) Addr() string {
	return c.addr
}

func (c *Client) Login(user, password string) error {
	if c.conn == nil {
		return ErrNoConnection
	}
	if err := c.conn.Login(user, password); err != nil {
		c.logged = false
		return err
	}
	c.logged = true
	return nil
}

func (c *Client) LoggedIn() bool {
	return c.conn != nil && c.logged
}

func (c *Client) List() ([]*ftp.Entry, error) {
	if c.conn == nil {
		return nil, ErrNoConnection
	}
	if !c.logged {
		return nil, ErrNotLoggedIn
	}
	return c.conn.List("")
}

func (c *Client) Download(remote, local string) error {
	if c.conn == nil {
		return ErrNoConnection
	}
	if !c.logged {
		return ErrNotLoggedIn
	}

	resp, err := c.conn.Retr(remote)
	if err != nil {
		return err
	}
	defer resp.Close()

	file, err := os.Create(local)
	if err != nil {
		return err
	}

	if _, err := io.Copy(file, resp); err != nil {
		file.Close()
		// Не оставляем недокачанный файл на диске.
		os.Remove(local)
		return err
	}

	return file.Close()
}

func (c *Client) Upload(local, remote string) error {
	if c.conn == nil {
		return ErrNoConnection
	}
	if !c.logged {
		return ErrNotLoggedIn
	}

	file, err := os.Open(local)
	if err != nil {
		return err
	}
	defer file.Close()

	return c.conn.Stor(remote, file)
}

func (c *Client) Close() error {
	if c.conn == nil {
		c.addr = ""
		c.logged = false
		return nil
	}
	err := c.conn.Quit()
	c.conn = nil
	c.addr = ""
	c.logged = false
	return err
}
