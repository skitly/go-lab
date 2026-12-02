
---

### Лабораторная 8 — `lab8/README.md`

```markdown
# Лабораторная работа 8 — REST API

## Задание
1. REST API (GET, POST, PUT, DELETE).
2. Подключение базы данных SQLite.
3. Обработка ошибок и валидация.
4. Пагинация и фильтрация.
5. Unit-тесты.
6. Документация (этот файл).

## Маршруты
- `GET /users` — список (с пагинацией `?page=1&limit=10` и фильтром `?name=Аня`).
- `GET /users/{id}` — один пользователь.
- `POST /users` — создать.
- `PUT /users/{id}` — обновить.
- `DELETE /users/{id}` — удалить.

## Запуск
```bash
go run main.go db.go