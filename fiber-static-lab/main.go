package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

func main() {
	const directory = "./public"
	const address = "127.0.0.1:3000"

	if err := os.MkdirAll(directory, 0755); err != nil {
		log.Fatal("Не удалось создать каталог: ", err)
	}

	app := fiber.New()
	app.Use("/", static.New(directory, static.Config{Browse: true}))

	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).SendString("Файл или каталог не найден")
	})

	log.Print("Файловый сервер http://", address)
	if err := app.Listen(address); err != nil {
		log.Fatal("Не удалось запустить сервер: ", err)
	}
}
