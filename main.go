package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"github.com/gofiber/fiber/v3"
	"gopkg.in/mail.v2"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type sender func(string) error
type service struct {
	mu            sync.Mutex
	send          sender
	now           func() time.Time
	hash          [32]byte
	active        bool
	expires, last time.Time
	attempts      int
}

func newApp(send sender, now func() time.Time) *fiber.App {
	s := &service{send: send, now: now}
	app := fiber.New(fiber.Config{BodyLimit: 1024})
	app.Get("/get_code", s.issue)
	app.Post("/confirm", s.confirm)
	return app
}
func (s *service) issue(c fiber.Ctx) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if !s.last.IsZero() && now.Sub(s.last) < time.Minute {
		return c.Status(429).JSON(fiber.Map{"error": "Повторите отправку через минуту"})
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return c.SendStatus(500)
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if err := s.send(code); err != nil {
		log.Printf("SMTP delivery failed: %v", err)
		return c.Status(502).JSON(fiber.Map{"error": "Не удалось отправить письмо"})
	}
	s.hash = sha256.Sum256([]byte(code))
	s.active = true
	s.expires = now.Add(5 * time.Minute)
	s.last = now
	s.attempts = 0
	return c.JSON(fiber.Map{"sent": true, "expires_in_seconds": 300})
}
func (s *service) confirm(c fiber.Ctx) error {
	var body struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(c.Body(), &body) != nil || len(body.Code) != 6 || strings.Trim(body.Code, "0123456789") != "" {
		return c.Status(400).JSON(fiber.Map{"error": "Нужен JSON с шестизначным строковым code"})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active || !s.now().Before(s.expires) {
		s.active = false
		return c.Status(400).JSON(fiber.Map{"valid": false, "error": "Код отсутствует или истёк"})
	}
	hash := sha256.Sum256([]byte(body.Code))
	s.attempts++
	if subtle.ConstantTimeCompare(hash[:], s.hash[:]) != 1 {
		if s.attempts >= 5 {
			s.active = false
		}
		return c.Status(400).JSON(fiber.Map{"valid": false})
	}
	s.active = false
	return c.JSON(fiber.Map{"valid": true})
}
func main() {
	from, to, password := os.Getenv("SMTP_USER"), os.Getenv("MAIL_TO"), os.Getenv("SMTP_PASSWORD")
	if from == "" || to == "" || password == "" {
		log.Fatal("Set SMTP_USER, MAIL_TO and SMTP_PASSWORD; do not commit credentials")
	}
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		host = "smtp.mail.ru"
	}
	port := 465
	if v := os.Getenv("SMTP_PORT"); v != "" {
		var e error
		port, e = strconv.Atoi(v)
		if e != nil || port < 1 || port > 65535 {
			log.Fatal("Invalid SMTP_PORT")
		}
	}
	d := mail.NewDialer(host, port, from, password)
	d.Timeout = 10 * time.Second
	if port == 465 {
		d.SSL = true
	} else {
		d.StartTLSPolicy = mail.MandatoryStartTLS
	}
	app := newApp(func(code string) error {
		m := mail.NewMessage()
		m.SetHeader("From", from)
		m.SetHeader("To", to)
		m.SetHeader("Subject", "Код подтверждения")
		m.SetBody("text/plain", "Код: "+code+"\nСрок действия: 5 минут.")
		return d.DialAndSend(m)
	}, time.Now)
	if err := app.Listen("127.0.0.1:3000"); err != nil {
		log.Fatal(err)
	}
}
