package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Вспомогательная функция для ошибок (Пункт 3)
func sendError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// Вспомогательная функция для JSON
func sendJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

// UsersHandler обрабатывает GET /users и POST /users
func UsersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Пункт 4. Пагинация и фильтрация
		nameFilter := r.URL.Query().Get("name")
		pageStr := r.URL.Query().Get("page")
		limitStr := r.URL.Query().Get("limit")

		page, _ := strconv.Atoi(pageStr)
		limit, _ := strconv.Atoi(limitStr)
		if page <= 0 { page = 1 }
		if limit <= 0 { limit = 10 }
		offset := (page - 1) * limit

		query := "SELECT id, name, age FROM users WHERE 1=1"
		args := []interface{}{}

		if nameFilter != "" {
			query += " AND name LIKE ?"
			args = append(args, "%"+nameFilter+"%")
		}

		query += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)

		rows, err := db.Query(query, args...)
		if err != nil {
			sendError(w, http.StatusInternalServerError, "Ошибка БД")
			return
		}
		defer rows.Close()

		users := []User{}
		for rows.Next() {
			var u User
			rows.Scan(&u.ID, &u.Name, &u.Age)
			users = append(users, u)
		}
		sendJSON(w, http.StatusOK, users)

	case http.MethodPost:
		// Пункт 3. Валидация
		var newUser User
		if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
			sendError(w, http.StatusBadRequest, "Неверный формат JSON")
			return
		}
		if strings.TrimSpace(newUser.Name) == "" || newUser.Age <= 0 {
			sendError(w, http.StatusBadRequest, "Имя не может быть пустым, а возраст должен быть > 0")
			return
		}

		res, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", newUser.Name, newUser.Age)
		if err != nil {
			sendError(w, http.StatusInternalServerError, "Ошибка сохранения")
			return
		}
		id, _ := res.LastInsertId()
		newUser.ID = int(id)

		sendJSON(w, http.StatusCreated, newUser)

	default:
		sendError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
	}
}

// SingleUserHandler обрабатывает GET, PUT, DELETE /users/{id}
func SingleUserHandler(w http.ResponseWriter, r *http.Request) {
	// Достаем ID из URL
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Неверный ID")
		return
	}

	// Проверяем, есть ли такой пользователь
	var existingUser User
	err = db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&existingUser.ID, &existingUser.Name, &existingUser.Age)
	if err != nil {
		sendError(w, http.StatusNotFound, "Пользователь не найден")
		return
	}

	switch r.Method {
	case http.MethodGet:
		sendJSON(w, http.StatusOK, existingUser)

	case http.MethodPut:
		var updatedUser User
		if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
			sendError(w, http.StatusBadRequest, "Неверный формат JSON")
			return
		}
		if strings.TrimSpace(updatedUser.Name) == "" || updatedUser.Age <= 0 {
			sendError(w, http.StatusBadRequest, "Ошибка валидации данных")
			return
		}

		_, err := db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", updatedUser.Name, updatedUser.Age, id)
		if err != nil {
			sendError(w, http.StatusInternalServerError, "Ошибка обновления")
			return
		}
		updatedUser.ID = id
		sendJSON(w, http.StatusOK, updatedUser)

	case http.MethodDelete:
		_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
		if err != nil {
			sendError(w, http.StatusInternalServerError, "Ошибка удаления")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		sendError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
	}
}

func main() {
	InitDB()
	defer db.Close()

	http.HandleFunc("/users", UsersHandler)
	http.HandleFunc("/users/", SingleUserHandler)

	fmt.Println("Сервер запущен на http://localhost:8085")
	http.ListenAndServe(":8085", nil)
}