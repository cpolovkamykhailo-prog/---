package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
)

const (
	listenAddr = ":8443"
	caCertFile = "certs/ca.crt"
	serverCert = "certs/server.crt"
	serverKey  = "certs/server.key"
	ackMessage = "[SERVER]: ALERT RECEIVED AND VERIFIED\n"
)

func main() {
	tlsConfig, err := buildServerTLSConfig()
	if err != nil {
		log.Fatalf("[СЕРВЕР] Не вдалося підготувати TLS-конфігурацію: %v", err)
	}

	listener, err := tls.Listen("tcp", listenAddr, tlsConfig)
	if err != nil {
		log.Fatalf("[СЕРВЕР] Не вдалося відкрити слухач на %s: %v", listenAddr, err)
	}
	defer listener.Close()

	fmt.Println("=== Захищений шлюз критичних сповіщень (mTLS: 8443) ===")
	fmt.Printf("[СЕРВЕР] Пул CA завантажено: %s\n", caCertFile)
	fmt.Printf("[СЕРВЕР] Слухач mTLS відкрито на порту %s\n", listenAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[СЕРВЕР] Помилка прийому з'єднання: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func buildServerTLSConfig() (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(serverCert, serverKey)
	if err != nil {
		return nil, fmt.Errorf("завантаження сертифіката сервера: %w", err)
	}

	caCert, err := os.ReadFile(caCertFile)
	if err != nil {
		return nil, fmt.Errorf("читання ca.crt: %w", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("не вдалося додати ca.crt до пулу довіри")
	}

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Printf("[ПІДКЛЮЧЕННЯ] Встановлено TLS-з'єднання від %s\n", conn.RemoteAddr())

	if tlsConn, ok := conn.(*tls.Conn); ok {
		if err := tlsConn.Handshake(); err != nil {
			log.Printf("[СЕРВЕР] TLS-рукостискання не вдалося: %v", err)
			return
		}
		state := tlsConn.ConnectionState()
		if len(state.PeerCertificates) > 0 {
			peer := state.PeerCertificates[0]
			fmt.Printf("[АУДИТ] Клієнт верифікований: CN=%s, Серійний номер=%s\n",
				peer.Subject.CommonName, peer.SerialNumber.String())
		}
	}

	message, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Printf("[СЕРВЕР] Помилка читання повідомлення: %v", err)
		return
	}
	fmt.Printf("[ПОВІДОМЛЕННЯ] Отримано інцидент: %s", message)

	if _, err := conn.Write([]byte(ackMessage)); err != nil {
		log.Printf("[СЕРВЕР] Помилка відправки відповіді: %v", err)
	}
}
