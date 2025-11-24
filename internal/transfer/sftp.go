package transfer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"satlogagent/internal/config"
	"satlogagent/internal/logger"
)

type SFTPClient struct {
	config     *config.ServerConfig
	sshClient  *ssh.Client
	sftpClient *sftp.Client
}

func NewSFTPClient(cfg *config.ServerConfig) *SFTPClient {
	return &SFTPClient{
		config: cfg,
	}
}

func (c *SFTPClient) Connect() error {
	addr := fmt.Sprintf("%s:%d", c.config.Host, c.config.Port)

	sshConfig := &ssh.ClientConfig{
		User: c.config.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(c.config.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	sshClient, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to SSH server: %w", err)
	}

	sftpClient, err := sftp.NewClient(sshClient)
	if err != nil {
		sshClient.Close()
		return fmt.Errorf("failed to create SFTP client: %w", err)
	}

	c.sshClient = sshClient
	c.sftpClient = sftpClient

	logger.Info("Connected to SFTP server %s", c.config.Name)
	return nil
}

func (c *SFTPClient) Disconnect() error {
	if c.sftpClient != nil {
		c.sftpClient.Close()
		c.sftpClient = nil
	}

	if c.sshClient != nil {
		c.sshClient.Close()
		c.sshClient = nil
	}

	logger.Info("Disconnected from SFTP server %s", c.config.Name)
	return nil
}

func (c *SFTPClient) UploadFile(localPath string, remotePath string, resume bool) error {
	if c.sftpClient == nil {
		if err := c.Connect(); err != nil {
			return err
		}
	}

	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer localFile.Close()

	localInfo, err := localFile.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	remoteDir := filepath.Dir(remotePath)
	if err := c.ensureRemoteDir(remoteDir); err != nil {
		return fmt.Errorf("failed to create remote directory: %w", err)
	}

	var startPos int64 = 0
	if resume {
		remoteInfo, err := c.sftpClient.Stat(remotePath)
		if err == nil && remoteInfo.Size() > 0 && remoteInfo.Size() < localInfo.Size() {
			startPos = remoteInfo.Size()
			logger.Info("Resuming upload from byte %d for file %s", startPos, localPath)
		}
	}

	var remoteFile *sftp.File
	if startPos > 0 {
		remoteFile, err = c.sftpClient.OpenFile(remotePath, os.O_WRONLY|os.O_APPEND)
		if err != nil {
			return fmt.Errorf("failed to open remote file for resume: %w", err)
		}

		if _, err := localFile.Seek(startPos, io.SeekStart); err != nil {
			remoteFile.Close()
			return fmt.Errorf("failed to seek local file: %w", err)
		}
	} else {
		remoteFile, err = c.sftpClient.Create(remotePath)
		if err != nil {
			return fmt.Errorf("failed to create remote file: %w", err)
		}
	}
	defer remoteFile.Close()

	logger.Info("Uploading file %s to %s (size: %d bytes)", localPath, remotePath, localInfo.Size())

	written, err := io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("failed to copy file data: %w", err)
	}

	logger.Info("Successfully uploaded file %s to server %s (%d bytes written)", localPath, c.config.Name, written)
	return nil
}

func (c *SFTPClient) ensureRemoteDir(path string) error {
	path = filepath.ToSlash(path)

	if path == "." || path == "/" || path == "" {
		return nil
	}

	if _, err := c.sftpClient.Stat(path); err == nil {
		return nil
	}

	parentDir := filepath.Dir(path)
	if parentDir != "." && parentDir != "/" {
		if err := c.ensureRemoteDir(parentDir); err != nil {
			return err
		}
	}

	if err := c.sftpClient.Mkdir(path); err != nil {
		if _, statErr := c.sftpClient.Stat(path); statErr == nil {
			return nil
		}
		return err
	}

	return nil
}

func (c *SFTPClient) GetProtocol() config.Protocol {
	return config.ProtocolSFTP
}
