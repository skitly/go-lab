package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
)

// Обработка одного клиента
func handleClient(conn net.Conn) {
	defer conn.Close()
	message, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Println("Получено:", message)
	conn.Write([]byte("ОК\n"))
}

func main() {
	listener, _ := net.Listen("tcp", ":8081")
	fmt.Println("Сервер на порту 8081 (нажми Ctrl+C для выхода)")

	// Контекст для graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			// Каждый клиент — в своей горутине
			go handleClient(conn)
		}
	}()

	// Ждём сигнала остановки
	<-ctx.Done()
	fmt.Println("\nЗавершение работы...")
	listener.Close()
}