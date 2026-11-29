package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/mail.v2"
)

const PORT = 465
const SMTP_LINK = "smtp.mail.ru"
const MAIL_FROM = "твоя почта"
const MAIL_TO = "почта кому будем отправлять"
const PASSWORD = "пароль"

var savedCode string

func main() {
	app := fiber.New()

	app.Get("/get_code", func(c fiber.Ctx) error {
		savedCode = strconv.Itoa(1000 + rand.Intn(9000))

		m := mail.NewMessage()
		m.SetHeader("From", MAIL_FROM)
		m.SetHeader("To", MAIL_TO)
		m.SetHeader("Subject", "HTML-письмо с вложением")

		m.SetBody("text/plain", "Если вы видите этот текст, ваш клиент не поддерживает HTML.")
		m.AddAlternative("text/html", "<h1>Привет!</h1><p>Это HTML-версия письма.</p>")

		d := mail.NewDialer(
			SMTP_LINK,
			PORT,
			MAIL_FROM,
			PASSWORD,
		)
		d.StartTLSPolicy = mail.MandatoryStartTLS

		if err := d.DialAndSend(m); err != nil {
			fmt.Println("Ошибка отпавления!", err)
			return c.Status(500).SendString("Ошибка отправки")
		}

		fmt.Println("Письмо отправлено!")
		time.Sleep(1 * time.Second)

		return c.SendString("Код отправлен на почту!")
	})

	app.Post("/confirm", func(c fiber.Ctx) error {
		var req struct {
			Code string `json:"code"`
		}

		if err := c.Bind().JSON(&req); err != nil {
			return c.Status(400).SendString("Неверный формат данных")
		}

		if req.Code == savedCode && savedCode != "" {
			savedCode = ""
			return c.SendString("Код верный! Доступ разрешен.")
		}

		return c.Status(400).SendString("Неверный код!")
	})

	app.Listen(":3000")
}
