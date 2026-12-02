package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Привет, мир!")
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем, что это POST
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}

	// Читаем JSON в map
	var data map[string]interface{}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Ошибка JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("Получен JSON:", data)
	fmt.Fprintln(w, "Данные приняты")
}

func main() {
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/data", dataHandler)

	fmt.Println("HTTP-сервер на http://localhost:8082")
	http.ListenAndServe(":8082", nil)
}