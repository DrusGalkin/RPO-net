package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func testApp(t *testing.T) (*fiber.App, string) {
	t.Helper()

	dir := t.TempDir()
	files := map[string]string{
		"hello.txt":             "Hello from Fiber v3!",
		"documents/example.txt": "вложенный файл",
	}
	for name, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return newApp(dir), dir
}

func doRequest(t *testing.T, app *fiber.App, target string) (*http.Response, string) {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil))
	if err != nil {
		t.Fatalf("запрос %s: %v", target, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("чтение ответа: %v", err)
	}
	return resp, string(body)
}

func TestServesFile(t *testing.T) {
	app, _ := testApp(t)

	resp, body := doRequest(t, app, "/hello.txt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("статус %d, ожидался 200", resp.StatusCode)
	}
	if body != "Hello from Fiber v3!" {
		t.Fatalf("неверное содержимое: %q", body)
	}
}

func TestServesNestedFile(t *testing.T) {
	app, _ := testApp(t)

	resp, body := doRequest(t, app, "/documents/example.txt")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("статус %d, ожидался 200", resp.StatusCode)
	}
	if !strings.Contains(body, "вложенный файл") {
		t.Fatalf("неверное содержимое: %q", body)
	}
}

func TestBrowsesDirectory(t *testing.T) {
	app, _ := testApp(t)

	resp, body := doRequest(t, app, "/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("статус %d, ожидался 200", resp.StatusCode)
	}
	if !strings.Contains(body, "hello.txt") {
		t.Fatalf("в листинге нет hello.txt:\n%s", body)
	}
}

func TestMissingFile(t *testing.T) {
	app, _ := testApp(t)

	resp, body := doRequest(t, app, "/missing.txt")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("статус %d, ожидался 404", resp.StatusCode)
	}
	if !strings.Contains(body, "Файл или каталог не найден") {
		t.Fatalf("нет сообщения 404: %q", body)
	}
}
