# Лабораторная работа №4. Файловый сервер на Go и Fiber v3

**Тема:** разработка HTTP-сервера, который показывает содержимое локального каталога
и раздаёт файлы через браузер и `curl`.

## 1. Цель работы

Освоить middleware `static` библиотеки Fiber v3, реализовать просмотр каталога,
скачивание файлов и корректный ответ `404` для отсутствующих файлов.

## 2. Используемые технологии

| Компонент | Версия / назначение |
| --- | --- |
| Go | 1.27.4 (Windows, amd64) |
| `github.com/gofiber/fiber/v3` | v3.7.0 — HTTP-сервер |
| `middleware/static` | раздача файлов и просмотр каталогов |
| `curl` | проверка ответов сервера из командной строки |

## 3. Структура проекта

```text
lab4-file-server/
├── go.mod
├── go.sum
├── main.go
├── README.md
├── public/
│   ├── hello.txt
│   └── documents/
│       └── example.pdf
└── screenshots/
    ├── 01-listing.jpeg
    ├── 02-hello-txt.jpeg
    └── 03-missing-404.jpeg
```

## 4. Исходный код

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
```

## 5. Как работает раздача файлов

`static.New(directory, static.Config{Browse: true})` подключается как обычный
handler через `app.Use("/")`. Он сопоставляет путь запроса с файлом внутри
каталога `public`: `/hello.txt` → `public/hello.txt`,
`/documents/example.pdf` → `public/documents/example.pdf`.

Параметр `Browse: true` включает просмотр содержимого каталогов: если в каталоге
нет `index.html`, вместо него генерируется HTML-страница со списком файлов и
ссылками. Если `static` не нашёл файл, управление переходит к следующему
обработчику, который возвращает статус `404` и текстовое сообщение.

В Fiber v3 используется именно `static.New`; метод `app.Static` относится к v2
и в этом проекте не применяется.

## 6. Запуск

```powershell
go run .
```

Сервер слушает `http://127.0.0.1:3000/` и автоматически создаёт каталог `public`,
если его нет.

## 7. Результаты проверки

### 7.1. Список файлов в браузере

Запрос `http://127.0.0.1:3000/` возвращает сгенерированную страницу со списком
каталога `public`: ссылку на каталог `documents` и файл `hello.txt`.

![Список файлов](screenshots/01-listing.jpeg)

### 7.2. Текстовый файл

Запрос `http://127.0.0.1:3000/hello.txt` отдаёт содержимое файла:

![hello.txt в браузере](screenshots/02-hello-txt.jpeg)

### 7.3. Отсутствующий файл

Запрос `http://127.0.0.1:3000/missing.txt` возвращает `404 Not Found`
и сообщение `Файл или каталог не найден`:

![404](screenshots/03-missing-404.jpeg)

### 7.4. Проверка через curl

```powershell
curl.exe http://127.0.0.1:3000/hello.txt
curl.exe -o downloaded.txt http://127.0.0.1:3000/hello.txt
curl.exe -i http://127.0.0.1:3000/missing.txt
```

Фактические результаты:

```text
Hello from Fiber v3!

HTTP/1.1 404 Not Found
Content-Type: text/plain; charset=utf-8
Content-Length: 48

Файл или каталог не найден
```

Коды ответов и типы содержимого:

| Запрос | Статус | Content-Type |
| --- | --- | --- |
| `GET /` | 200 | `text/html; charset=utf-8` |
| `GET /hello.txt` | 200 | `text/plain; charset=utf-8` |
| `GET /documents/example.pdf` | 200 | `application/pdf` |
| `GET /documents/` | 200 | `text/html; charset=utf-8` |
| `GET /missing.txt` | 404 | `text/plain; charset=utf-8` |

Скачанный через `curl -o downloaded.txt` файл содержит ту же строку
`Hello from Fiber v3!`, что и исходный `public/hello.txt`.

### 7.5. Занятый порт

При запуске второго экземпляра сервера программа выводит сообщение и завершается
без паники:

```text
Файловый сервер: http://127.0.0.1:3000
Не удалось запустить сервер: failed to listen: failed to listen: listen tcp4 127.0.0.1:3000:
bind: Only one usage of each socket address (protocol/network address/port) is normally permitted.
```

## 8. Вывод

Разработан HTTP-сервер на Fiber v3, который раздаёт файлы из каталога `public`,
показывает содержимое вложенных каталогов и корректно отвечает `404` на запросы
несуществующих файлов. Работа проверена в браузере и через `curl`: файлы
отдаются с правильными типами содержимого, скачанная копия совпадает с исходным
файлом, ошибки запуска и отсутствующие файлы обрабатываются понятными сообщениями.
