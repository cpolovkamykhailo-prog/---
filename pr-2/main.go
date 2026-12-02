package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

const listenAddr = ":9000"

func main() {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Printf("[СЕРВЕР] TCP-слухач успішно відкрито на порту %s", listenAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[СЕРВЕР] помилка прийняття з'єднання: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	remote := conn.RemoteAddr()
	log.Printf("[ПІДКЛЮЧЕННЯ] Новий клієнт підключився: %s", remote)
	defer log.Printf("[ВІДКЛЮЧЕННЯ] Клієнт відключився: %s", remote)

	fmt.Fprintf(conn, "[СЕРВЕР] Ласкаво просимо до мережевого сервісу диспетчеризації!\r\n")

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		command, argument, _ := strings.Cut(line, " ")
		switch strings.ToUpper(command) {
		case "ECHO":
			fmt.Fprintf(conn, "[ECHO]: %s\r\n", argument)
		case "TIME":
			fmt.Fprintf(conn, "[TIME]: %s\r\n", time.Now().Format(time.RFC3339))
		case "CLOSE", "QUIT":
			fmt.Fprintf(conn, "[СЕРВЕР] До побачення!\r\n")
			return
		default:
			fmt.Fprintf(conn, "[ПОМИЛКА]: невідома команда %q. Доступні команди: ECHO <текст>, TIME, CLOSE, QUIT\r\n", command)
		}
	}
}
