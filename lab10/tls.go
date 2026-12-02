package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

func main() {
	go func() {
		cert, _ := tls.LoadX509KeyPair("cert.pem", "key.pem")
		config := &tls.Config{Certificates: []tls.Certificate{cert}}
		listener, _ := tls.Listen("tcp", ":8443", config)
		defer listener.Close()
		fmt.Println("TLS Сервер запущен на :8443")

		conn, _ := listener.Accept()
		defer conn.Close()
		msg, _ := bufio.NewReader(conn).ReadString('\n')
		fmt.Print("Сервер получил: ", msg)
		conn.Write([]byte("TLS соединение установлено\n"))
	}()

	time.Sleep(1 * time.Second)

	config := &tls.Config{InsecureSkipVerify: true}
	conn, err := tls.Dial("tcp", "localhost:8443", config)
	if err != nil {
		fmt.Println("Ошибка TLS:", err)
		return
	}
	defer conn.Close()

	conn.Write([]byte("Привет по TLS\n"))
	reply, _ := bufio.NewReader(conn).ReadString('\n')
	fmt.Print("Клиент получил: ", reply)
}