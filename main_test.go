package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

type fakeSender struct {
	mu    sync.Mutex
	to    string
	code  string
	err   error
	calls int
}

func (f *fakeSender) SendCode(to, code string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls++
	f.to = to
	f.code = code
	return f.err
}

func (f *fakeSender) last() (string, string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.to, f.code, f.calls
}

func TestGetCodeAndConfirm(t *testing.T) {
	sender := &fakeSender{}
	app := newTestApp(sender, "")

	resp := doRequest(t, app, http.MethodGet, "/get_code?email=user@example.com", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /get_code: код %d, тело %q", resp.StatusCode, readBody(t, resp))
	}

	to, code, calls := sender.last()
	if calls != 1 {
		t.Fatalf("SendCode вызван %d раз, ожидался 1", calls)
	}
	if to != "user@example.com" {
		t.Fatalf("письмо отправлено на %q", to)
	}
	if len(code) != defaultCodeLength {
		t.Fatalf("длина кода = %d", len(code))
	}

	payload := fmt.Sprintf(`{"email":"user@example.com","code":%q}`, code)
	resp = doRequest(t, app, http.MethodPost, "/confirm", payload)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /confirm: код %d, тело %q", resp.StatusCode, readBody(t, resp))
	}

	var result struct {
		Valid  bool   `json:"valid"`
		Status string `json:"status"`
	}
	decodeBody(t, resp, &result)

	if !result.Valid {
		t.Fatalf("код не подтверждён: %s", result.Status)
	}
}

func TestConfirmWrongCode(t *testing.T) {
	sender := &fakeSender{}
	app := newTestApp(sender, "")

	doRequest(t, app, http.MethodGet, "/get_code?email=user@example.com", "")
	_, code, _ := sender.last()

	payload := fmt.Sprintf(`{"email":"user@example.com","code":%q}`, differentCode(code))
	resp := doRequest(t, app, http.MethodPost, "/confirm", payload)

	var result struct {
		Valid  bool   `json:"valid"`
		Status string `json:"status"`
	}
	decodeBody(t, resp, &result)

	if result.Valid {
		t.Fatal("неверный код признан валидным")
	}
	if result.Status != "неверный код" {
		t.Fatalf("status = %q", result.Status)
	}
}

func TestGetCodeWithoutEmail(t *testing.T) {
	app := newTestApp(&fakeSender{}, "")

	resp := doRequest(t, app, http.MethodGet, "/get_code", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("код %d, ожидался %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestGetCodeUsesDefaultEmail(t *testing.T) {
	sender := &fakeSender{}
	app := newTestApp(sender, "default@example.com")

	resp := doRequest(t, app, http.MethodGet, "/get_code", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("код %d, тело %q", resp.StatusCode, readBody(t, resp))
	}

	to, _, _ := sender.last()
	if to != "default@example.com" {
		t.Fatalf("письмо отправлено на %q", to)
	}
}

func TestGetCodeInvalidEmail(t *testing.T) {
	app := newTestApp(&fakeSender{}, "")

	resp := doRequest(t, app, http.MethodGet, "/get_code?email=not-an-email", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("код %d, ожидался %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestGetCodeSenderError(t *testing.T) {
	sender := &fakeSender{err: errors.New("smtp down")}
	app := newTestApp(sender, "")

	resp := doRequest(t, app, http.MethodGet, "/get_code?email=user@example.com", "")
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("код %d, ожидался %d", resp.StatusCode, http.StatusBadGateway)
	}

	// Код не должен остаться в хранилище, если письмо не отправилось.
	_, code, _ := sender.last()
	payload := fmt.Sprintf(`{"email":"user@example.com","code":%q}`, code)
	resp = doRequest(t, app, http.MethodPost, "/confirm", payload)

	var result struct {
		Valid bool `json:"valid"`
	}
	decodeBody(t, resp, &result)
	if result.Valid {
		t.Fatal("код подтверждён, хотя письмо не отправлено")
	}
}

func TestConfirmInvalidJSON(t *testing.T) {
	app := newTestApp(&fakeSender{}, "")

	resp := doRequest(t, app, http.MethodPost, "/confirm", "not json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("код %d, ожидался %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestConfirmEmptyCode(t *testing.T) {
	app := newTestApp(&fakeSender{}, "")

	resp := doRequest(t, app, http.MethodPost, "/confirm", `{"email":"user@example.com"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("код %d, ожидался %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func newTestApp(sender codeSender, defaultTo string) *fiber.App {
	api := &api{
		store:     newCodeStore(time.Minute, 3),
		sender:    sender,
		logger:    log.New(io.Discard, "", 0),
		defaultTo: defaultTo,
		ttl:       time.Minute,
	}

	app := fiber.New()
	app.Get("/get_code", api.getCode)
	app.Post("/confirm", api.confirm)
	return app
}

func doRequest(t *testing.T, app *fiber.App, method, target, body string) *http.Response {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("чтение тела ответа: %v", err)
	}
	return string(body)
}

func decodeBody(t *testing.T, resp *http.Response, v any) {
	t.Helper()

	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("разбор JSON: %v", err)
	}
}
