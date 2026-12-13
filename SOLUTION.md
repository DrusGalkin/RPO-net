# Лабораторная №4 — файловый сервер Fiber v3

Гаджиясулов Магомед, 9/2-РПО-25/1.

Цель: изучить раздачу статических файлов по HTTP и просмотр каталогов.

Структура: main.go, main_test.go, go.mod, go.sum, public/hello.txt и public/documents/example.txt.

В main.go используется middleware static.New с Browse: true. Это включает список файлов, если в каталоге нет index.html. URL /hello.txt соответствует public/hello.txt, вложенный URL — файлу во вложенном каталоге. Если middleware не находит файл, следующий обработчик возвращает HTTP 404 и понятный текст. public автоматически создаётся при запуске. Сервер слушает 127.0.0.1:3000.

Запуск: go mod download, затем go run . из корня проекта. Для сборки Windows: go build -o file-server.exe .

Проверка во втором терминале:

    curl.exe http://127.0.0.1:3000/
    curl.exe -o downloaded.txt http://127.0.0.1:3000/hello.txt
    Get-FileHash public/hello.txt, downloaded.txt
    curl.exe http://127.0.0.1:3000/documents/example.txt
    curl.exe -i http://127.0.0.1:3000/missing.txt

Хеши должны совпадать, отсутствующий файл возвращает 404. Запускать из корня проекта, иначе относительный путь public укажет на другой каталог. Для остановки нажать Ctrl+C.

Выполнены go build, go vet, go test -v ./... и реальные HTTP-запросы к локальному серверу: список, скачивание, вложенный файл, 404. Скачанный текст побайтово совпал с исходным. Второй экземпляр на занятом порту завершился с ошибкой bind. Фактические результаты — integration_results.txt.

Вывод: HTTP-клиент получает ресурсы по URL, middleware сопоставляет их с файлами в public, а статус 404 отличает отсутствующий ресурс от успешного ответа 200.
