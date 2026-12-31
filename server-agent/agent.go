package main

import (
	"crypto/tls"
	"fmt"
	"io"
)

func main() {
	cert, err := tls.LoadX509KeyPair("../certificates/server-agent.crt", "../certificates/server-agent.key")

	if err != nil {
		fmt.Println("Failed to load server certificate and key:", err)
		return
	}
	config := &tls.Config{
		MinVersion:   tls.VersionTLS13,
		Certificates: []tls.Certificate{cert},
	}

	listener, err := tls.Listen("tcp", "localhost:8443", config)
	if err != nil {
		fmt.Println("Failed to start server agent listener:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server agent listening on localhost:8443")

	for {
		clientAgentConnection, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept connection:", err)
			continue
		}
		go handleClientAgentConnection(clientAgentConnection.(*tls.Conn))
	}
}

func handleClientAgentConnection(conn *tls.Conn) {
	defer conn.Close()

	if err := conn.Handshake(); err != nil {
		fmt.Println("TLS handshake failed:", err)
		return
	}

	fmt.Println("Accepted connection from client agent:", conn.RemoteAddr())

	if _, err := io.Copy(conn, conn); err != nil {
		fmt.Println("Error copying data:", err)
		return
	}
}
