package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func main() {
	// Create upload directory
	uploadDir := "./sftp_uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal(err)
	}

	absPath, _ := filepath.Abs(uploadDir)

	// Server configuration
	config := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == "testuser" && string(pass) == "testpass" {
				log.Printf("✓ Authentication successful for user: %s", c.User())
				return nil, nil
			}
			log.Printf("✗ Authentication failed for user: %s", c.User())
			return nil, fmt.Errorf("invalid credentials")
		},
	}

	// Generate temporary RSA key
	log.Println("Generating server key...")
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal("Failed to generate private key:", err)
	}

	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}

	privateKeyBytes := pem.EncodeToMemory(privateKeyPEM)
	signer, err := ssh.ParsePrivateKey(privateKeyBytes)
	if err != nil {
		log.Fatal("Failed to parse private key:", err)
	}

	config.AddHostKey(signer)

	// Start listening
	listener, err := net.Listen("tcp", "127.0.0.1:2222")
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}
	defer listener.Close()

	fmt.Println("========================================")
	fmt.Println("SFTP Test Server Started")
	fmt.Println("========================================")
	fmt.Printf("Host:     127.0.0.1\n")
	fmt.Printf("Port:     2222\n")
	fmt.Printf("Username: testuser\n")
	fmt.Printf("Password: testpass\n")
	fmt.Printf("Upload Directory: %s\n", absPath)
	fmt.Println("========================================")
	fmt.Println("Waiting for connections...")
	fmt.Println()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Failed to accept connection:", err)
			continue
		}

		go handleConnection(conn, config, uploadDir)
	}
}

func handleConnection(netConn net.Conn, config *ssh.ServerConfig, uploadDir string) {
	defer netConn.Close()

	log.Printf("→ New connection from %s", netConn.RemoteAddr())

	sshConn, chans, reqs, err := ssh.NewServerConn(netConn, config)
	if err != nil {
		log.Printf("✗ SSH handshake failed: %v", err)
		return
	}
	defer sshConn.Close()

	log.Printf("✓ SSH connection established from %s", sshConn.RemoteAddr())

	go ssh.DiscardRequests(reqs)

	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			newChannel.Reject(ssh.UnknownChannelType, "unknown channel type")
			continue
		}

		channel, requests, err := newChannel.Accept()
		if err != nil {
			log.Printf("✗ Failed to accept channel: %v", err)
			continue
		}

		go handleChannel(channel, requests, uploadDir)
	}
}

func handleChannel(channel ssh.Channel, requests <-chan *ssh.Request, uploadDir string) {
	defer channel.Close()

	for req := range requests {
		if req.Type == "subsystem" && string(req.Payload[4:]) == "sftp" {
			req.Reply(true, nil)
			log.Println("✓ SFTP subsystem started")

			// Create server with working directory option
			absUploadDir, _ := filepath.Abs(uploadDir)
			server, err := sftp.NewServer(
				channel,
				sftp.WithServerWorkingDirectory(absUploadDir),
			)
			if err != nil {
				log.Printf("✗ SFTP server init error: %v", err)
				return
			}
			defer server.Close()

			log.Printf("→ Serving SFTP (working directory: %s)...", absUploadDir)
			if err := server.Serve(); err != nil && err != io.EOF {
				log.Printf("✗ SFTP error: %v", err)
			}

			// Count files in upload directory
			entries, _ := os.ReadDir(uploadDir)
			fileCount := len(entries)
			log.Printf("✓ SFTP session ended. Files in upload dir: %d", fileCount)

			// List uploaded files
			if fileCount > 0 {
				log.Println("  Uploaded files:")
				for _, entry := range entries {
					info, _ := entry.Info()
					log.Printf("    - %s (%d bytes)", entry.Name(), info.Size())
				}
			}
			return
		}
		req.Reply(false, nil)
	}
}
