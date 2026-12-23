# Лабораторная работа № 4. Файловый сервер на Go

Цель работы — открыть через HTTP доступ к локальному каталогу и проверить скачивание файлов.

## Запуск

В PowerShell из папки `fiber-static-lab` при установленном Go 1.26 или новее выполните

```powershell
go version
go mod download
go run .
```

Откройте [список файлов](http://127.0.0.1:3000/). Сервер доступен только на этом компьютере. Для остановки нажмите Ctrl+C.

## Структура и принцип работы

- `main.go` создаёт папку public и запускает сервер.
- `go.mod` и `go.sum` фиксируют зависимости и их контрольные суммы.
- `public/hello.txt` и `public/documents/example.pdf` служат для проверки скачивания.
- `files.png` содержит снимок страницы со списком файлов.

Обработчик `static.New` ищет файлы в папке public относительно рабочего каталога. Параметр `Browse: true` позволяет просматривать каталоги без index.html. Если файл не найден, следующий обработчик возвращает HTTP 404.

## Исходный код main.go

```go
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
```

## Проверка

![Содержимое каталога public в Chromium](files.png)

Во втором окне PowerShell из папки проекта выполните

```powershell
curl.exe http://127.0.0.1:3000/hello.txt
curl.exe -o downloaded.txt http://127.0.0.1:3000/hello.txt
fc.exe /b public\hello.txt downloaded.txt
curl.exe -o copy.pdf http://127.0.0.1:3000/documents/example.pdf
fc.exe /b public\documents\example.pdf copy.pdf
curl.exe -i http://127.0.0.1:3000/missing.txt
```

### Результаты на Linux с Go 1.26.0 и Fiber v3.8.0

В корневом каталоге видны hello.txt и documents. Внутри documents доступен example.pdf. Запрос к hello.txt вернул `Hello from Fiber v3!`. Сравнение командой cmp подтвердило побайтовое совпадение обеих скачанных копий с исходными файлами.

Ответ на запрос /missing.txt без заголовков

```text
HTTP/1.1 404 Not Found

Файл или каталог не найден
```

При запуске из пустой папки программа создала public. Второй экземпляр завершился с сообщением `bind: address already in use`, так как первый уже слушал порт 3000.

## Вывод

Сервер показывает содержимое каталогов и передаёт текстовые и двоичные файлы без изменений. Для отсутствующего пути клиент получает код 404 и пояснение на русском языке.
