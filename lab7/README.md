
---

### Лабораторная 7 — `lab7/README.md`

```markdown
# Лабораторная работа 7

## Задание
1. TCP-сервер (`task1_server.go`).
2. TCP-клиент (`task2_client.go`).
3. Асинхронный сервер с Graceful Shutdown (`task3_async.go`).
4. HTTP-сервер (GET /hello, POST /data) (`task4_http.go`).
5. Маршруты и Middleware (логирование) (`task5_middleware.go`).
6. Веб-сокеты (чат) (`task6_websocket.go`).
Для 6 задания нужна библиотека go get github.com/gorilla/websocket

## Запуск
Каждый пункт — отдельный файл. Из корня проекта:
```bash
go run ./lab7/task1_server.go
go run ./lab7/task2_client.go
# и т.д.