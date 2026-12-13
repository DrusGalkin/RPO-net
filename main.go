package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

const (
	directory = "./public"
	address   = "127.0.0.1:3000"
)

// newApp собирает приложение: раздача файлов с просмотром каталогов
// и обработчик 404 для всего, что не найдено в public.
func newApp(dir string) *fiber.App {
	app := fiber.New()

	app.Use("/", static.New(dir, static.Config{
		Browse: true,
	}))

	app.Use(func(c fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).
			SendString("Файл или каталог не найден")
	})

	return app
}

func main() {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		log.Fatalf("Не удалось создать каталог с файлами: %v", err)
	}

	app := newApp(directory)

	log.Printf("Файловый сервер: http://%s", address)
	if err := app.Listen(address); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
