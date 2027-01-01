package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"sync"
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

	// Establish connection with origin-server
	originConnection, err := net.Dial("tcp", "127.0.0.1:8000")
	if err != nil {
		fmt.Println("Failed to connect to origin server:", err)
		return
	}
	defer originConnection.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		_, err := io.Copy(originConnection, conn)
		if err != nil {
			fmt.Println("Error copying from client agent connection to origin server connection:", err)
			conn.Close()
			originConnection.Close()
			return
		}
		originConnection.(*net.TCPConn).CloseWrite()
	}()

	go func() {
		defer wg.Done()
		_, err := io.Copy(conn, originConnection)
		if err != nil {
			fmt.Println("Error copying from origin server connection to client agent connection:", err)
			conn.Close()
			originConnection.Close()
			return
		}
		conn.CloseWrite()
	}()

	wg.Wait()

	fmt.Println("Tunnel connection closed:", conn.RemoteAddr())
}
