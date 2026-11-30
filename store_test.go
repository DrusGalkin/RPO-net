package main

import (
	"strings"
	"testing"
	"time"
)

func TestCodeStoreIssueAndVerify(t *testing.T) {
	store := newCodeStore(time.Minute, 3)

	code, err := store.issue("User@Example.com")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if len(code) != defaultCodeLength {
		t.Fatalf("длина кода = %d, ожидалась %d", len(code), defaultCodeLength)
	}

	valid, reason := store.verify("user@example.com", code)
	if !valid {
		t.Fatalf("код не подтверждён: %s", reason)
	}

	// Код одноразовый.
	valid, reason = store.verify("user@example.com", code)
	if valid {
		t.Fatalf("код подтверждён повторно: %s", reason)
	}
	if reason != "код не запрашивался" {
		t.Fatalf("status = %q, ожидался %q", reason, "код не запрашивался")
	}
}

func TestCodeStoreWrongCode(t *testing.T) {
	store := newCodeStore(time.Minute, 2)

	code, err := store.issue("user@example.com")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	wrong := differentCode(code)

	valid, reason := store.verify("user@example.com", wrong)
	if valid || reason != "неверный код" {
		t.Fatalf("verify(wrong) = %v, %q", valid, reason)
	}

	valid, reason = store.verify("user@example.com", wrong)
	if valid || reason != "превышено число попыток" {
		t.Fatalf("verify(wrong, 2) = %v, %q", valid, reason)
	}

	// После лимита попыток код удалён, даже правильный уже не подходит.
	valid, reason = store.verify("user@example.com", code)
	if valid || reason != "код не запрашивался" {
		t.Fatalf("verify(correct after limit) = %v, %q", valid, reason)
	}
}

func TestCodeStoreExpiry(t *testing.T) {
	store := newCodeStore(time.Minute, 3)

	now := time.Now()
	store.now = func() time.Time { return now }

	code, err := store.issue("user@example.com")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}

	now = now.Add(2 * time.Minute)

	valid, reason := store.verify("user@example.com", code)
	if valid || reason != "код истёк" {
		t.Fatalf("verify(expired) = %v, %q", valid, reason)
	}
}

func TestGenerateCode(t *testing.T) {
	code, err := generateCode(6)
	if err != nil {
		t.Fatalf("generateCode: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("длина кода = %d, ожидалась 6", len(code))
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			t.Fatalf("код содержит не цифру: %q", code)
		}
	}
}

func differentCode(code string) string {
	if strings.HasPrefix(code, "0") {
		return "1" + code[1:]
	}
	return "0" + code[1:]
}
