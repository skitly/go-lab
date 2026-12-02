package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"strconv"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type Transaction struct {
	ID       int     `json:"id"`
	UserID   int     `json:"user_id"`
	Amount   float64 `json:"amount"`
	Type     string  `json:"type"`
	Category string  `json:"category"`
	Date     string  `json:"date"`
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite", "./finance.db")
	if err != nil { log.Fatal(err) }

	createTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		amount REAL,
		type TEXT,
		category TEXT,
		date TEXT,
		FOREIGN KEY(user_id) REFERENCES users(id)
	);`
	_, err = db.Exec(createTable)
	if err != nil { log.Fatal(err) }
}

// Регистрация
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { return }
	var req struct { Username, Password string }
	json.NewDecoder(r.Body).Decode(&req)

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	_, err := db.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", req.Username, string(hash))
	if err != nil {
		http.Error(w, "Пользователь уже существует", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "Успешная регистрация")
}

// Авторизация (упрощенная, без JWT для простоты сдачи)
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { return }
	var req struct { Username, Password string }
	json.NewDecoder(r.Body).Decode(&req)

	var hash string
	var userID int
	err := db.QueryRow("SELECT id, password_hash FROM users WHERE username = ?", req.Username).Scan(&userID, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}
	// В реальном проекте тут выдается JWT токен. Для простоты шлем ID.
	json.NewEncoder(w).Encode(map[string]int{"user_id": userID})
}

// Получение и добавление транзакций
func transactionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "Не указан пользователь", http.StatusUnauthorized)
		return
	}

	if r.Method == http.MethodGet {
		rows, _ := db.Query("SELECT id, amount, type, category, date FROM transactions WHERE user_id = ?", userID)
		defer rows.Close()

		var txs []Transaction
		for rows.Next() {
			var t Transaction
			rows.Scan(&t.ID, &t.Amount, &t.Type, &t.Category, &t.Date)
			txs = append(txs, t)
		}
		json.NewEncoder(w).Encode(txs)

	} else if r.Method == http.MethodPost {
		var t Transaction
		json.NewDecoder(r.Body).Decode(&t)
		t.UserID, _ = strconv.Atoi(userID)
		t.Date = time.Now().Format("2006-01-02 15:04")

		_, err := db.Exec("INSERT INTO transactions (user_id, amount, type, category, date) VALUES (?, ?, ?, ?, ?)",
			t.UserID, t.Amount, t.Type, t.Category, t.Date)
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}

func main() {
	initDB()
	defer db.Close()

	// Раздача статических файлов (HTML)
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	// API маршруты
	http.HandleFunc("/api/register", registerHandler)
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/transactions", transactionsHandler)

	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}