package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	// Слушаем порт 8080 по протоколу TCP
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Сервер запущен на порту 8080...")

	// Ждём подключения
	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()
	fmt.Println("Клиент подключился!")

	// Читаем сообщение от клиента
	message, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Print("Получено сообщение: ", message)

	// Отправляем ответ
	conn.Write([]byte("Сообщение получено\n"))
}