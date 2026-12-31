package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

func main() {
	// Client acts as a proxy to accept connections from applications and forward them to the server agent
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		fmt.Println("Failed to start client agent proxy listener:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Client agent proxy listening on 127.0.0.1:8080")

	for {
		appConnection, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept connection:", err)
			continue
		}
		fmt.Println("Accepted connection from application:", appConnection.RemoteAddr())
		go handleAppConnection(appConnection)
	}
}

func handleAppConnection(conn net.Conn) {
	defer conn.Close()

	cert, err := os.ReadFile("../certificates/server-agent.crt")
	if err != nil {
		fmt.Println("Failed to read certificate:", err)
		return
	}

	certPool := x509.NewCertPool()

	if !certPool.AppendCertsFromPEM(cert) {
		fmt.Println("Failed to load certificate")
		return
	}

	config := &tls.Config{
		MinVersion: tls.VersionTLS13,
		RootCAs:    certPool,
	}

	serverAgentConnection, err := tls.Dial("tcp", "localhost:8443", config)
	if err != nil {
		fmt.Println("Failed to connect to server agent:", err)
		return
	}
	defer serverAgentConnection.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		_, err := io.Copy(serverAgentConnection, conn)
		if err != nil {
			fmt.Println("Error copying from application connection to server agent connection:", err)
			conn.Close()
			serverAgentConnection.Close()
			return
		}
		serverAgentConnection.CloseWrite()
	}()

	go func() {
		defer wg.Done()

		_, err := io.Copy(conn, serverAgentConnection)
		if err != nil {
			fmt.Println("Error copying from server agent connection to application connection:", err)
			conn.Close()
			serverAgentConnection.Close()
			return
		}
		conn.(*net.TCPConn).CloseWrite()
	}()
	wg.Wait()
}
