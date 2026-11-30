package main

import (
	"fmt"
	"log"
	"time"

	"gopkg.in/mail.v2"
)

// codeSender отправляет код подтверждения на email.
type codeSender interface {
	SendCode(to, code string) error
}

type smtpSender struct {
	host     string
	port     int
	username string
	password string
	from     string
	ttl      time.Duration
	timeout  time.Duration
}

func (s *smtpSender) SendCode(to, code string) error {
	m := mail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Код подтверждения")
	m.SetBody("text/plain", fmt.Sprintf(
		"Ваш код подтверждения: %s\n\nКод действует %s.\nЕсли вы не запрашивали код, просто проигнорируйте письмо.",
		code, humanDuration(s.ttl),
	))
	m.AddAlternative("text/html", fmt.Sprintf(
		`<p>Ваш код подтверждения:</p><p style="font-size:24px;font-weight:bold;letter-spacing:4px">%s</p><p>Код действует %s.</p>`,
		code, humanDuration(s.ttl),
	))

	d := mail.NewDialer(s.host, s.port, s.username, s.password)
	d.Timeout = s.timeout

	// Порт 465 — неявный TLS (SMTPS), остальные — STARTTLS.
	if s.port == 465 {
		d.SSL = true
	} else {
		d.StartTLSPolicy = mail.MandatoryStartTLS
	}

	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("SMTP %s:%d: %w", s.host, s.port, err)
	}

	return nil
}

// logSender используется в dev-режиме, когда SMTP не настроен.
type logSender struct {
	logger *log.Logger
}

func (s *logSender) SendCode(to, code string) error {
	s.logger.Printf("DEV-режим: код для %s: %s", to, code)
	return nil
}

func humanDuration(d time.Duration) string {
	switch {
	case d >= time.Minute && d%time.Minute == 0:
		return fmt.Sprintf("%d мин", int(d.Minutes()))
	case d >= time.Second:
		return fmt.Sprintf("%d сек", int(d.Seconds()))
	default:
		return d.String()
	}
}
