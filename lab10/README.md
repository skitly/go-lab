
---

### Лабораторная 10 — `lab10/README.md`

```markdown
# Лабораторная работа 10 — Безопасность

## Задание
1. Хэширование (MD5, SHA-256, SHA-512) — `hash.go`.
2. Симметричное шифрование AES — `aes.go`.
3. Асимметричное шифрование и подпись RSA — `rsa.go`.
4. Защищённый канал TLS — `tls.go`.
5. JWT-токены — `jwt.go`.
6. Сессии и защита от CSRF — `csrf.go`.

## Запуск
Каждый файл запускается отдельно:
```bash
go run hash.go
go run aes.go
go run rsa.go
# и т.д.
Перед запуском TLS сгенерируй сертификат:
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=localhost"

Перед запуском JWT установи библиотеку:
go get github.com/golang-jwt/jwt/v5