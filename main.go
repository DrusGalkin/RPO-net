// Простой файловый сервер на Fiber v3.
//
// Сервер раздаёт файлы из каталога ./public, показывает содержимое
// вложенных каталогов и возвращает 404, если файл не найден.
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
		log.Fatalf("Не удалось создать каталог с файлами: %v", err)
	}

	app := fiber.New()

	// Раздаём файлы и показываем содержимое каталогов.
	app.Use("/", static.New(directory, static.Config{
		Browse: true,
	}))

	// Если static не нашёл файл, запрос попадёт в этот обработчик.
	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).
			SendString("Файл или каталог не найден")
	})

	log.Printf("Файловый сервер: http://%s", address)
	if err := app.Listen(address); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
