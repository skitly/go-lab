package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
)

var sessions = map[string]string{}

func main() {
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 16)
		rand.Read(b)
		sessionID := hex.EncodeToString(b)
		sessions[sessionID] = "user123"

		http.SetCookie(w, &http.Cookie{Name: "session_id", Value: sessionID, HttpOnly: true})
		fmt.Fprintln(w, "Вы вошли. Сессия создана.")
	})

	http.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil || sessions[cookie.Value] == "" {
			http.Error(w, "Доступ запрещен", http.StatusUnauthorized)
			return
		}
		fmt.Fprintln(w, "Личный кабинет пользователя:", sessions[cookie.Value])
	})

	http.ListenAndServe(":8086", nil)
}