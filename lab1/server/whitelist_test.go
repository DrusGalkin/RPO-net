package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewWhitelist(t *testing.T) {
	valid := []string{
		"127.0.0.1",
		"127.0.0.1, ::1",
		"10.0.0.0/8, 192.168.1.0/24",
	}
	for _, spec := range valid {
		if _, err := newWhitelist(spec); err != nil {
			t.Errorf("newWhitelist(%q): %v", spec, err)
		}
	}

	invalid := []string{"", "  ", "300.1.1.1", "10.0.0.0/33", "не-ip"}
	for _, spec := range invalid {
		if _, err := newWhitelist(spec); err == nil {
			t.Errorf("newWhitelist(%q): ожидалась ошибка", spec)
		}
	}
}

func TestWhitelistAllowed(t *testing.T) {
	wl := mustWhitelist(t, "127.0.0.1, 10.0.0.0/8, ::1")

	tests := []struct {
		remote string
		want   bool
	}{
		{"127.0.0.1:9000", true},
		{"10.1.2.3:1234", true},
		{"[::1]:9000", true},
		{"[::ffff:10.1.2.3]:1234", true},
		{"192.168.1.1:9000", false},
		{"8.8.8.8:53", false},
		{"not-an-address", false},
	}

	for _, tc := range tests {
		if got := wl.allowed(tc.remote); got != tc.want {
			t.Errorf("allowed(%s) = %v, ожидалось %v", tc.remote, got, tc.want)
		}
	}
}

func TestHandlerAllowsWhitelistedIP(t *testing.T) {
	handler := testHandler(t, "127.0.0.1")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("код ответа = %d, ожидался %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("неожиданный ответ: %q", rec.Body.String())
	}
}

func TestHandlerRejectsOutsideWhitelist(t *testing.T) {
	handler := testHandler(t, "127.0.0.1")

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.RemoteAddr = "192.168.1.10:1234"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("код ответа = %d, ожидался %d", rec.Code, http.StatusForbidden)
	}
	if !strings.Contains(rec.Body.String(), "доступ запрещён") {
		t.Fatalf("неожиданный ответ: %q", rec.Body.String())
	}
}

func TestEcho(t *testing.T) {
	handler := testHandler(t, "127.0.0.1")

	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("привет"))
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("код ответа = %d, ожидался %d", rec.Code, http.StatusOK)
	}

	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("разбор JSON: %v", err)
	}
	if resp["message"] != "привет" {
		t.Fatalf("message = %q, ожидалось %q", resp["message"], "привет")
	}
}

func TestEchoRejectsEmptyMessage(t *testing.T) {
	handler := testHandler(t, "127.0.0.1")

	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("   "))
	req.RemoteAddr = "127.0.0.1:54321"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("код ответа = %d, ожидался %d", rec.Code, http.StatusBadRequest)
	}
}

func testHandler(t *testing.T, allow string) http.Handler {
	t.Helper()
	return newHandler(mustWhitelist(t, allow), log.New(io.Discard, "", 0))
}

func mustWhitelist(t *testing.T, spec string) *whitelist {
	t.Helper()

	wl, err := newWhitelist(spec)
	if err != nil {
		t.Fatalf("newWhitelist(%q): %v", spec, err)
	}
	return wl
}
