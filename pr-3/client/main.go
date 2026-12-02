package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
)

const (
	serverAddr = "127.0.0.1:8443"
	caCertFile = "certs/ca.crt"
	clientCert = "certs/client.crt"
	clientKey  = "certs/client.key"
	alertText  = "CRITICAL_ERROR: Database connection timeout on node-04\n"
)

func main() {
	tlsConfig, err := buildClientTLSConfig()
	if err != nil {
		log.Fatalf("[КЛІЄНТ] Не вдалося підготувати TLS-конфігурацію: %v", err)
	}
	fmt.Printf("[КЛІЄНТ] Завантажено сертифікат клієнта: %s (CN=dispatcher-agent-01)\n", clientCert)

	fmt.Printf("[КЛІЄНТ] Підключення до шлюзу %s...\n", serverAddr)
	conn, err := tls.Dial("tcp", serverAddr, tlsConfig)
	if err != nil {
		log.Fatalf("[КЛІЄНТ] Не вдалося підключитися: %v", err)
	}
	defer conn.Close()

	fmt.Printf("[КЛІЄНТ] mTLS-рукостискання успішне. Протокол: %s\n", tlsVersionName(conn.ConnectionState().Version))

	fmt.Printf("[КЛІЄНТ] Відправка алерту: %s", alertText)
	if _, err := conn.Write([]byte(alertText)); err != nil {
		log.Fatalf("[КЛІЄНТ] Помилка відправки повідомлення: %v", err)
	}

	response, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatalf("[КЛІЄНТ] Помилка читання відповіді сервера: %v", err)
	}
	fmt.Printf("[КЛІЄНТ] Відповідь від сервера: %s", response)
	fmt.Println("[КЛІЄНТ] Сесію успішно завершено.")
}

func buildClientTLSConfig() (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(clientCert, clientKey)
	if err != nil {
		return nil, fmt.Errorf("завантаження сертифіката клієнта: %w", err)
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
		RootCAs:      caCertPool,
	}, nil
}

func tlsVersionName(version uint16) string {
	switch version {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	default:
		return fmt.Sprintf("0x%04x", version)
	}
}
