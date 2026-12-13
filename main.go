package main

import (
 "log"
 "os"
 "github.com/gofiber/fiber/v3"
 "github.com/gofiber/fiber/v3/middleware/static"
)

func newApp(directory string) (*fiber.App, error) {
 if err := os.MkdirAll(directory,0755); err != nil { return nil,err }
 app := fiber.New()
 app.Use("/", static.New(directory,static.Config{Browse:true}))
 app.Use(func(c fiber.Ctx) error {
  return c.Status(fiber.StatusNotFound).SendString("Файл или каталог не найден")
 })
 return app,nil
}

func main() {
 app,err := newApp("./public")
 if err != nil { log.Fatal(err) }
 log.Print("Файловый сервер: http://127.0.0.1:3000")
 if err := app.Listen("127.0.0.1:3000"); err != nil { log.Fatal(err) }
}
