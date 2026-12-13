package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func request(t *testing.T, app *fiber.App, method, path, body string) (int, map[string]any) {
	t.Helper()
	q := httptest.NewRequest(method, path, strings.NewReader(body))
	q.Header.Set("Content-Type", "application/json")
	r, e := app.Test(q)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Body.Close()
	b, e := io.ReadAll(r.Body)
	if e != nil {
		t.Fatal(e)
	}
	var v map[string]any
	if e = json.Unmarshal(b, &v); e != nil {
		t.Fatalf("%s: %v", b, e)
	}
	return r.StatusCode, v
}
func TestCodeLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	code := ""
	sent := 0
	app := newApp(func(s string) error { code = s; sent++; return nil }, func() time.Time { return now })
	check := func(method, path, body string, want int) {
		t.Helper()
		status, _ := request(t, app, method, path, body)
		if status != want {
			t.Fatalf("%s %s: status %d want %d", method, path, status, want)
		}
	}
	check("POST", "/confirm", `{"code":"123456"}`, 400)
	check("GET", "/get_code", "", 200)
	if len(code) != 6 || sent != 1 {
		t.Fatal("no six-digit delivery")
	}
	check("GET", "/get_code", "", 429)
	valid := fmt.Sprintf(`{"code":%q}`, code)
	check("POST", "/confirm", `{"code":123456}`, 400)
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	check("POST", "/confirm", fmt.Sprintf(`{"code":%q}`, wrong), 400)
	check("POST", "/confirm", valid, 200)
	check("POST", "/confirm", valid, 400)
	now = now.Add(time.Minute)
	check("GET", "/get_code", "", 200)
	now = now.Add(5 * time.Minute)
	check("POST", "/confirm", fmt.Sprintf(`{"code":%q}`, code), 400)
	check("GET", "/get_code", "", 200)
	valid = fmt.Sprintf(`{"code":%q}`, code)
	wrong = "000000"
	if code == wrong {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		check("POST", "/confirm", fmt.Sprintf(`{"code":%q}`, wrong), 400)
	}
	check("POST", "/confirm", valid, 400)
}
func TestMailFailure(t *testing.T) {
	app := newApp(func(string) error { return errors.New("test SMTP unavailable") }, time.Now)
	s, v := request(t, app, "GET", "/get_code", "")
	if s != 502 || v["sent"] == true {
		t.Fatal(s, v)
	}
	s, _ = request(t, app, "POST", "/confirm", `{"code":"123456"}`)
	if s != 400 {
		t.Fatal(s)
	}
}
