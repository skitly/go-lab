package main

import (
	"fmt"
	"net/http"
	"time"
)

// Middleware для логирования
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Printf("[LOG] %s %s ", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		fmt.Printf("(заняло %v)\n", time.Since(start))
	})
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Привет!")
}

func goodbye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Пока!")
}

func main() {
	// Мультиплексор (маршрутизатор)
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)
	mux.HandleFunc("/goodbye", goodbye)

	// Оборачиваем всё в middleware
	handler := loggingMiddleware(mux)

	fmt.Println("Сервер на http://localhost:8083")
	http.ListenAndServe(":8083", handler)
}