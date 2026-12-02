package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Подключаемся к серверу
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()

	// Читаем строку от пользователя
	fmt.Print("Введите сообщение: ")
	reader := bufio.NewReader(os.Stdin)
	message, _ := reader.ReadString('\n')

	// Отправляем серверу
	conn.Write([]byte(message))

	// Ждём ответ
	response, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Print("Ответ сервера: ", response)
}