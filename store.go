package main

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"
)

const (
	defaultCodeLength  = 6
	defaultMaxAttempts = 5
)

type codeEntry struct {
	code      string
	expiresAt time.Time
	attempts  int
}

// codeStore хранит коды подтверждения в памяти.
type codeStore struct {
	mu          sync.Mutex
	entries     map[string]codeEntry
	ttl         time.Duration
	maxAttempts int
	now         func() time.Time
}

func newCodeStore(ttl time.Duration, maxAttempts int) *codeStore {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if maxAttempts <= 0 {
		maxAttempts = defaultMaxAttempts
	}

	return &codeStore{
		entries:     make(map[string]codeEntry),
		ttl:         ttl,
		maxAttempts: maxAttempts,
		now:         time.Now,
	}
}

// issue создаёт новый код для email и возвращает его.
func (s *codeStore) issue(email string) (string, error) {
	code, err := generateCode(defaultCodeLength)
	if err != nil {
		return "", err
	}

	email = normalizeEmail(email)
	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()

	for key, entry := range s.entries {
		if now.After(entry.expiresAt) {
			delete(s.entries, key)
		}
	}

	s.entries[email] = codeEntry{
		code:      code,
		expiresAt: now.Add(s.ttl),
	}

	return code, nil
}

// verify проверяет код и возвращает статус проверки.
// Успешный код одноразовый; после лимита неверных попыток код удаляется.
func (s *codeStore) verify(email, code string) (bool, string) {
	email = normalizeEmail(email)
	code = strings.TrimSpace(code)

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[email]
	if !ok {
		return false, "код не запрашивался"
	}
	if s.now().After(entry.expiresAt) {
		delete(s.entries, email)
		return false, "код истёк"
	}
	if entry.attempts >= s.maxAttempts {
		delete(s.entries, email)
		return false, "превышено число попыток"
	}

	entry.attempts++
	if subtle.ConstantTimeCompare([]byte(entry.code), []byte(code)) == 1 {
		delete(s.entries, email)
		return true, "код подтверждён"
	}

	if entry.attempts >= s.maxAttempts {
		delete(s.entries, email)
		return false, "превышено число попыток"
	}

	s.entries[email] = entry
	return false, "неверный код"
}

func (s *codeStore) remove(email string) {
	s.mu.Lock()
	delete(s.entries, normalizeEmail(email))
	s.mu.Unlock()
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func generateCode(length int) (string, error) {
	if length <= 0 {
		length = defaultCodeLength
	}

	var b strings.Builder
	b.Grow(length)

	for range length {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", fmt.Errorf("генерация кода: %w", err)
		}
		b.WriteByte(byte('0' + n.Int64()))
	}

	return b.String(), nil
}
