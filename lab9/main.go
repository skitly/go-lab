package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var (
	baseURL = "http://localhost:8085/users"
	token   string
)

// Отправка запроса с токеном (Пункт 4)
func doRequest(method, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Обработка ответов (Пункт 2)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ошибка сервера (%d)", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// Форматирование вывода (Пункт 2)
func printUsers(users []User) {
	fmt.Println("--- Список пользователей ---")
	for _, u := range users {
		fmt.Printf("ID: %d | Имя: %-10s | Возраст: %d\n", u.ID, u.Name, u.Age)
	}
}

func main() {
	// Авторизация (Пункт 4)
	fmt.Println("=== АВТОРИЗАЦИЯ ===")
	var login, password string
	fmt.Print("Логин: ")
	fmt.Scan(&login)
	fmt.Print("Пароль: ")
	fmt.Scan(&password)

	if login != "" && password != "" {
		token = "secret-token-12345" // Имитация токена
		fmt.Println("Вы вошли в систему! Токен сохранен.")
	} else {
		fmt.Println("Ошибка входа.")
		return
	}

	var choice int
	for {
		// Консольный интерфейс (Пункт 3)
		fmt.Println("\n=== ГЛАВНОЕ МЕНЮ ===")
		fmt.Println("1. Посмотреть всех пользователей")
		fmt.Println("2. Добавить пользователя")
		fmt.Println("3. Обновить пользователя")
		fmt.Println("4. Удалить пользователя")
		fmt.Println("0. Выход")
		fmt.Print("Выбор: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			resp, err := doRequest("GET", baseURL, nil)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			var users []User
			json.Unmarshal(resp, &users)
			printUsers(users)

		case 2:
			var name string
			var age int
			fmt.Print("Имя: ")
			fmt.Scan(&name)
			fmt.Print("Возраст: ")
			fmt.Scan(&age)

			newUser := User{Name: name, Age: age}
			body, _ := json.Marshal(newUser)
			resp, err := doRequest("POST", baseURL, body)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			fmt.Println("Пользователь создан:", string(resp))

		case 3:
			var id, age int
			var name string
			fmt.Print("ID пользователя для обновления: ")
			fmt.Scan(&id)
			fmt.Print("Новое имя: ")
			fmt.Scan(&name)
			fmt.Print("Новый возраст: ")
			fmt.Scan(&age)

			updatedUser := User{Name: name, Age: age}
			body, _ := json.Marshal(updatedUser)
			url := fmt.Sprintf("%s/%d", baseURL, id)
			_, err := doRequest("PUT", url, body)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			fmt.Println("Пользователь обновлен!")

		case 4:
			var id int
			fmt.Print("ID пользователя для удаления: ")
			fmt.Scan(&id)
			url := fmt.Sprintf("%s/%d", baseURL, id)
			_, err := doRequest("DELETE", url, nil)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			fmt.Println("Пользователь удален!")

		case 0:
			fmt.Println("Выход...")
			return

		default:
			fmt.Println("Неверный выбор.")
		}
	}
}