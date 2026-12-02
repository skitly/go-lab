package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var clients = make(map[*websocket.Conn]bool)
var mu sync.Mutex

func handleConnections(w http.ResponseWriter, r *http.Request) {
	// Обновляем HTTP до WebSocket
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer ws.Close()

	// Добавляем клиента в список
	mu.Lock()
	clients[ws] = true
	mu.Unlock()

	// Читаем сообщения от клиента
	for {
		var msg string
		err := ws.ReadJSON(&msg)
		if err != nil {
			mu.Lock()
			delete(clients, ws)
			mu.Unlock()
			break
		}

		// Рассылаем всем
		mu.Lock()
		for client := range clients {
			client.WriteJSON("Клиент: " + msg)
		}
		mu.Unlock()
	}
}

func main() {
	http.HandleFunc("/ws", handleConnections)
	fmt.Println("Чат на http://localhost:8084/ws")
	http.ListenAndServe(":8084", nil)
}