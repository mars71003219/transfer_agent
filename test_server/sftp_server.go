package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const (
	host     = "127.0.0.1"
	port     = 2222
	username = "testuser"
	password = "testpass"
)

func main() {
	// Create upload directory
	uploadDir := "./sftp_uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal(err)
	}

	config := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == username && string(pass) == password {
				return nil, nil
			}
			return nil, fmt.Errorf("invalid credentials")
		},
	}

	// Generate server key
	privateKey, err := generatePrivateKey()
	if err != nil {
		log.Fatal(err)
	}
	config.AddHostKey(privateKey)

	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Printf("SFTP Test Server started on %s:%d", host, port)
	log.Printf("Credentials: %s / %s", username, password)
	log.Printf("Upload directory: %s", uploadDir)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go handleConnection(conn, config, uploadDir)
	}
}

func handleConnection(netConn net.Conn, config *ssh.ServerConfig, uploadDir string) {
	defer netConn.Close()

	sshConn, chans, reqs, err := ssh.NewServerConn(netConn, config)
	if err != nil {
		log.Printf("SSH handshake failed: %v", err)
		return
	}
	defer sshConn.Close()

	log.Printf("New SSH connection from %s", sshConn.RemoteAddr())

	go ssh.DiscardRequests(reqs)

	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			newChannel.Reject(ssh.UnknownChannelType, "unknown channel type")
			continue
		}

		channel, requests, err := newChannel.Accept()
		if err != nil {
			log.Printf("Failed to accept channel: %v", err)
			continue
		}

		go func(in <-chan *ssh.Request) {
			for req := range in {
				if req.Type == "subsystem" && string(req.Payload[4:]) == "sftp" {
					req.Reply(true, nil)

					server, err := sftp.NewServer(channel, sftp.WithServerWorkingDirectory(uploadDir))
					if err != nil {
						log.Printf("SFTP server init error: %v", err)
						return
					}

					log.Printf("SFTP session started")
					if err := server.Serve(); err != nil && err != io.EOF {
						log.Printf("SFTP server error: %v", err)
					}
					log.Printf("SFTP session ended")
					return
				}
				req.Reply(false, nil)
			}
		}(requests)
	}
}

func generatePrivateKey() (ssh.Signer, error) {
	// For testing, use a hardcoded key
	privateKeyPEM := []byte(`-----BEGIN OPENSSH PRIVATE KEY-----
b3BlbnNzaC1rZXktdjEAAAAABG5vbmUAAAAEbm9uZQAAAAAAAAABAAABlwAAAAdzc2gtcn
NhAAAAAwEAAQAAAYEAuMZ8VzJw4fE7TqLjVRnGcthqPJ3xmYqEcqFVFvZvVHLqBf7rGpgC
Qz4XZB6P5vxC8dOHqRF7YvwdMvvCXvGOPVGdYYfhx8cVvLjqP2P5vGhpN8fC4F0sTJXH
OPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJX
HOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJ
XHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sT
JXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0s
TJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3AAAFgAoRvgoKEb4KAAAAdzc2gtcnNhAAAB
gQC4xnxXMnDh8TtOouNVGcZy2Go8nfGZioRyoVUW9m9UcuoF/usamAJDPhdkHo/m/ELx
04epEXti/B0y+8Je8Y49UZ1hh+HHxxW8uOo/Y/m8aGk3x8LgXSxMlcc48N/k/e8aGk3x
8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aGk3
x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aGk
3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aG
k3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/e8a
Gk3x8LgXSxMlcc48N/k/e8aGk3x8LgXSxMlcc48N/k/cAAAAAwEAAQAAAYAKfvL7vN9x
wT8FqLj3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJ
XHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sT
JXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0s
TJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0
sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3AAAAwQDU8q
fvL7vN9xwT8FqLj3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8
fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN
8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3vGhpN8fC4F0sTJXHOPDf5P3====
-----END OPENSSH PRIVATE KEY-----`)

	return ssh.ParsePrivateKey(privateKeyPEM)
}
