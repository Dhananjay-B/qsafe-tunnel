# QSafe Tunnel

QSafe Tunnel is a lightweight, bidirectional communication tunnel written
in Go, designed to enable post-quantum secure communication between
applications without requiring changes to their existing cryptographic
implementations.

The project aims to bridge the gap between legacy applications and
post-quantum cryptography (PQC) by introducing a secure communication
channel between two independent agents.

> **Project Status:** Early-stage MVP. Bidirectional TCP communication
> over TLS 1.3 is implemented. Explicit post-quantum cryptographic
> configuration and validation are planned.

## How It Works

QSafe Tunnel consists of two components:

- **Client Agent:** Acts as a local TCP proxy, accepting application
  connections and forwarding traffic over a secure TLS connection.
- **Server Agent:** Accepts TLS connections from the client agent and
  is designed to relay traffic to the destination application.

```text
Application
    ↕ TCP
Client Agent (:8080)
    ↕ Secure TLS Tunnel (:8443)
Server Agent
    ↕ TCP (Planned)
Origin Server
```

For every incoming application connection, the client agent establishes
a dedicated TLS connection with the server agent. Traffic is transferred
bidirectionally using concurrent Go routines.

The current implementation uses the server agent as an echo server
to validate end-to-end communication.

## Features

- Bidirectional TCP tunneling over TLS 1.3.
- Concurrent connection handling.
- Application-independent traffic forwarding.
- Server certificate verification.
- TCP and TLS connection lifecycle management.
- Lightweight implementation using Go's standard library.

## Getting Started

### Prerequisites

- Go
- OpenSSL
- Netcat or Ncat (for testing)

### 1. Generate Certificates

Generate a temporary self-signed certificate for local testing.

```bash
mkdir certificates
```

```bash
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout certificates/server-agent.key \
  -out certificates/server-agent.crt \
  -days 365 -subj "/CN=localhost" \
  -addext "subjectAltName=DNS:localhost"
```

The server agent uses the certificate and private key, while the
client agent uses only the certificate to establish trust.

### 2. Start the Server Agent

From the project root:

```bash
go run ./server-agent
```

The server agent listens for incoming TLS connections on port `8443`.

### 3. Start the Client Agent

Open a separate terminal:

```bash
go run ./client-agent
```

The client agent listens for incoming application connections on
port `8080`.

### 4. Test the Tunnel

Connect to the client agent using Netcat:

```bash
nc -v 127.0.0.1 8080
```

Send any message:

```text
Hello QSafe Tunnel!
```

The message travels through the TLS tunnel to the server agent,
which echoes it back through the same channel.

## Project Structure

```text
qsafe-tunnel/
├── certificates/
│   ├── server-agent.crt
│   └── server-agent.key
├── client-agent/
│   ├── agent.go
│   └── client-agent.exe
├── server-agent/
│   └── agent.go
├── .gitignore
├── go.mod
└── README.md
```

| Component | Description |
|-----------|-------------|
| `client-agent/` | Client-side TCP proxy and TLS connection handler |
| `server-agent/` | Server-side TLS listener and traffic handler |
| `certificates/` | Locally generated TLS certificates and private keys |
| `go.mod` | Go module definition and dependency management |
| `.gitignore` | Excludes private keys, binaries and other local artifacts |

## Roadmap

- [x] Client-side TCP proxy
- [x] Server-side TLS listener
- [x] Bidirectional communication
- [x] Concurrent connection handling
- [x] Certificate-based server authentication
- [ ] Origin server integration
- [ ] Hybrid post-quantum key exchange configuration
- [ ] Mutual TLS authentication
- [ ] Configurable tunnel endpoints
- [ ] Transparent application traffic interception
- [ ] Performance and security benchmarking

## Security Notice

QSafe Tunnel is currently an experimental project and is not intended
for production use.

TLS 1.3 alone does not guarantee post-quantum security. The negotiated
cryptographic algorithms must be explicitly evaluated and validated.

Never commit private keys to the repository.

## Contact

**Dhananjay Bhujbal**

Security Engineer | Cryptography & Post-Quantum Security Enthusiast

- GitHub: [Dhananjay-B](https://github.com/Dhananjay-B)
- Website: [One More Lens](https://onemorelens.co.in)

Contributions, feedback and technical discussions are welcome.