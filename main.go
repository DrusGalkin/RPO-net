package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/mail"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
)

type config struct {
	Addr        string
	SMTPHost    string
	SMTPPort    int
	SMTPUser    string
	SMTPPass    string
	MailFrom    string
	MailTo      string
	CodeTTL     time.Duration
	MaxAttempts int
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	cfg := loadConfig()

	var sender codeSender
	if cfg.SMTPUser == "" || cfg.SMTPPass == "" {
		logger.Print("SMTP не настроен (SMTP_USER/SMTP_PASSWORD): включён dev-режим, коды выводятся в лог")
		sender = &logSender{logger: logger}
	} else {
		sender = &smtpSender{
			host:     cfg.SMTPHost,
			port:     cfg.SMTPPort,
			username: cfg.SMTPUser,
			password: cfg.SMTPPass,
			from:     cfg.MailFrom,
			ttl:      cfg.CodeTTL,
			timeout:  15 * time.Second,
		}
		logger.Printf("SMTP: %s:%d, отправитель %s", cfg.SMTPHost, cfg.SMTPPort, cfg.MailFrom)
	}

	api := &api{
		store:     newCodeStore(cfg.CodeTTL, cfg.MaxAttempts),
		sender:    sender,
		logger:    logger,
		defaultTo: cfg.MailTo,
		ttl:       cfg.CodeTTL,
	}

	app := fiber.New(fiber.Config{
		AppName:      "lab2-mail-confirm",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 25 * time.Second,
		IdleTimeout:  60 * time.Second,
	})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/get_code", api.getCode)
	app.Post("/confirm", api.confirm)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Printf("сервер запущен на http://%s", cfg.Addr)

	if err := app.Listen(cfg.Addr, fiber.ListenConfig{
		DisableStartupMessage: true,
		GracefulContext:       ctx,
		ShutdownTimeout:       5 * time.Second,
	}); err != nil {
		logger.Fatalf("сервер: %v", err)
	}

	logger.Print("сервер остановлен")
}

type api struct {
	store     *codeStore
	sender    codeSender
	logger    *log.Logger
	defaultTo string
	ttl       time.Duration
}

// getCode — GET /get_code?email=user@example.com
// Генерирует код, отправляет его на почту и возвращает статус отправки.
func (a *api) getCode(c fiber.Ctx) error {
	email := strings.TrimSpace(c.Query("email"))
	if email == "" {
		email = a.defaultTo
	}
	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "укажите email: /get_code?email=user@example.com",
		})
	}
	if err := validateEmail(email); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	code, err := a.store.issue(email)
	if err != nil {
		a.logger.Printf("генерация кода для %s: %v", email, err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "не удалось сгенерировать код",
		})
	}

	if err := a.sender.SendCode(email, code); err != nil {
		a.store.remove(email)
		a.logger.Printf("отправка кода на %s: %v", email, err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": "не удалось отправить письмо",
		})
	}

	a.logger.Printf("код отправлен на %s", email)

	return c.JSON(fiber.Map{
		"status":     "sent",
		"email":      email,
		"expires_in": int(a.ttl.Seconds()),
	})
}

type confirmRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// confirm — POST /confirm с JSON {"email":"...","code":"..."}.
// Возвращает статус валидности кода.
func (a *api) confirm(c fiber.Ctx) error {
	var req confirmRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": `ожидается JSON вида {"email":"user@example.com","code":"123456"}`,
		})
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		email = a.defaultTo
	}
	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "укажите email"})
	}
	if err := validateEmail(email); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if strings.TrimSpace(req.Code) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "укажите код"})
	}

	valid, reason := a.store.verify(email, req.Code)
	a.logger.Printf("проверка кода для %s: valid=%v (%s)", email, valid, reason)

	return c.JSON(fiber.Map{
		"email":  email,
		"valid":  valid,
		"status": reason,
	})
}

func loadConfig() config {
	cfg := config{
		Addr:        getenv("APP_ADDR", "127.0.0.1:3000"),
		SMTPHost:    getenv("SMTP_HOST", "smtp.mail.ru"),
		SMTPPort:    getenvInt("SMTP_PORT", 465),
		SMTPUser:    strings.TrimSpace(os.Getenv("SMTP_USER")),
		SMTPPass:    os.Getenv("SMTP_PASSWORD"),
		MailFrom:    strings.TrimSpace(os.Getenv("MAIL_FROM")),
		MailTo:      strings.TrimSpace(os.Getenv("MAIL_TO")),
		CodeTTL:     getenvDuration("CODE_TTL", 5*time.Minute),
		MaxAttempts: getenvInt("CODE_MAX_ATTEMPTS", 5),
	}
	if cfg.MailFrom == "" {
		cfg.MailFrom = cfg.SMTPUser
	}
	return cfg
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func validateEmail(email string) error {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return fmt.Errorf("некорректный email")
	}
	return nil
}
