
Лабораторные работы по языку программирования Go.

## Как запускать

Все команды выполняются из **корня** проекта (папка `go-lab`).

### 1. Базовые лабы (1–6)
Запускаются одной командой:
```bash
go run ./lab1
go run ./lab2
go run ./lab3
go run ./lab4
go run ./lab5
go run ./lab6

### 2. Сетевая лабораторная (7)
# Задание 1 (Сервер и Клиент) — запускать в двух разных терминалах
go run lab7/task1_server.go
go run lab7/task2_client.go

# Задание 3 (Асинхронный сервер)
go run lab7/task3_async.go

# Задание 4 (HTTP-сервер)
go run lab7/task4_http.go

# Задание 5 (Middleware)
go run lab7/task5_middleware.go

# Задание 6 (WebSockets) - перед запуском: go get github.com/gorilla/websocket
go run lab7/task6_websocket.go

### 3. REST API и Клиент (8–9)
Для 8-й лабы сервер запускается с двумя файлами:
go run lab8/main.go lab8/db.go

Для 9-й лабы (запускать в отдельном окне, пока сервер из лабы 8 работает):
go run lab9/main.go

### 4. Безопасность (10)
Каждый файл в 10-й лабе запускается отдельно:
go run lab10/hash.go
go run lab10/aes.go
go run lab10/rsa.go
go run lab10/tls.go
go run lab10/jwt.go
go run lab10/csrf.go
