package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateAndGetUser(t *testing.T) {
	// Инициализируем БД для тестов
	InitDB()
	defer db.Close()

	// 1. Тест POST /users
	body := []byte(`{"name": "Аня", "age": 20}`)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	UsersHandler(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Ожидался код 201, получен %d", rr.Code)
	}

	// 2. Тест GET /users/1
	reqGet, _ := http.NewRequest("GET", "/users/1", nil)
	rrGet := httptest.NewRecorder()
	SingleUserHandler(rrGet, reqGet)

	if rrGet.Code != http.StatusOK {
		t.Errorf("Ожидался код 200, получен %d", rrGet.Code)
	}
}

func TestValidationError(t *testing.T) {
	InitDB()
	defer db.Close()

	// Пытаемся создать пользователя с пустым именем
	body := []byte(`{"name": "", "age": -5}`)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	UsersHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Ожидался код 400 (Ошибка валидации), получен %d", rr.Code)
	}
}