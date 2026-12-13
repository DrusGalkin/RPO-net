package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeSession struct {
	loginErr error
	listErr  error
	getErr   error
	putErr   error

	closed bool
	logins [][2]string
	gets   [][2]string
	puts   [][2]string
	listed bool
	names  []string
}

func (f *fakeSession) Login(user, pass string) error {
	f.logins = append(f.logins, [2]string{user, pass})
	return f.loginErr
}

func (f *fakeSession) List() ([]string, error) {
	f.listed = true
	return f.names, f.listErr
}

func (f *fakeSession) Download(remote, local string) error {
	f.gets = append(f.gets, [2]string{remote, local})
	return f.getErr
}

func (f *fakeSession) Upload(local, remote string) error {
	f.puts = append(f.puts, [2]string{local, remote})
	return f.putErr
}

func (f *fakeSession) Close() error {
	f.closed = true
	return nil
}

func run(t *testing.T, fs *fakeSession, dialErr error, input string) string {
	t.Helper()

	var out bytes.Buffer
	a := &app{
		in:  strings.NewReader(input),
		out: &out,
		dial: func(string) (session, error) {
			if dialErr != nil {
				return nil, dialErr
			}
			return fs, nil
		},
	}
	if err := a.run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestListWithoutConnection(t *testing.T) {
	out := run(t, &fakeSession{}, nil, "list\nquit\n")
	if !strings.Contains(out, noConnection) {
		t.Fatalf("нет сообщения об отсутствии соединения:\n%s", out)
	}
}

func TestUnknownCommand(t *testing.T) {
	out := run(t, &fakeSession{}, nil, "help\nquit\n")
	if !strings.Contains(out, "Неизвестная команда") {
		t.Fatalf("нет сообщения о неизвестной команде:\n%s", out)
	}
}

func TestConnectFailure(t *testing.T) {
	out := run(t, nil, errors.New("dial error"), "connect 127.0.0.1:1\nquit\n")
	if !strings.Contains(out, "Не удалось подключиться к серверу") {
		t.Fatalf("нет сообщения об ошибке подключения:\n%s", out)
	}
}

func TestLoginFailure(t *testing.T) {
	fs := &fakeSession{loginErr: errors.New("bad credentials")}
	out := run(t, fs, nil, "connect ftp.example:21\nlogin user wrong\nquit\n")
	if !strings.Contains(out, "Ошибка авторизации") {
		t.Fatalf("нет сообщения об ошибке авторизации:\n%s", out)
	}
	if len(fs.logins) != 1 || fs.logins[0] != [2]string{"user", "wrong"} {
		t.Fatalf("login не вызван с нужными аргументами: %#v", fs.logins)
	}
}

func TestGetUsesRemoteBaseName(t *testing.T) {
	fs := &fakeSession{}
	out := run(t, fs, nil, "connect ftp.example:21\nget docs/readme.txt\nquit\n")
	if len(fs.gets) != 1 {
		t.Fatalf("get не вызван: %#v", fs.gets)
	}
	if fs.gets[0] != [2]string{"docs/readme.txt", "readme.txt"} {
		t.Fatalf("неверные аргументы get: %#v", fs.gets[0])
	}
	if !strings.Contains(out, "Файл сохранён: readme.txt") {
		t.Fatalf("нет сообщения о сохранении:\n%s", out)
	}
}

func TestPutMissingLocalFile(t *testing.T) {
	fs := &fakeSession{}
	out := run(t, fs, nil, "connect ftp.example:21\nput definitely-missing-file.txt\nquit\n")
	if len(fs.puts) != 0 {
		t.Fatalf("upload не должен вызываться: %#v", fs.puts)
	}
	if !strings.Contains(out, "Локальный файл не найден") {
		t.Fatalf("нет сообщения об отсутствии файла:\n%s", out)
	}
}

func TestPutUsesLocalBaseName(t *testing.T) {
	dir := t.TempDir()
	local := filepath.Join(dir, "upload.txt")
	if err := os.WriteFile(local, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	fs := &fakeSession{}
	run(t, fs, nil, "connect ftp.example:21\nput "+local+"\nquit\n")

	if len(fs.puts) != 1 {
		t.Fatalf("put не вызван: %#v", fs.puts)
	}
	if fs.puts[0] != [2]string{local, "upload.txt"} {
		t.Fatalf("неверные аргументы put: %#v", fs.puts[0])
	}
}

func TestListPrintsEntries(t *testing.T) {
	fs := &fakeSession{names: []string{"docs/", "readme.txt"}}
	out := run(t, fs, nil, "connect ftp.example:21\nlist\nquit\n")
	if !strings.Contains(out, "docs/") || !strings.Contains(out, "readme.txt") {
		t.Fatalf("список не выведен:\n%s", out)
	}
}

func TestQuitClosesConnection(t *testing.T) {
	fs := &fakeSession{}
	run(t, fs, nil, "connect ftp.example:21\nquit\n")
	if !fs.closed {
		t.Fatal("соединение не закрыто")
	}
}
