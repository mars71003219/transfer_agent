package transfer

import (
	"crypto/tls"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/jlaffaye/ftp"
	"satlogagent/internal/config"
	"satlogagent/internal/logger"
)

type FTPSClient struct {
	config *config.ServerConfig
	conn   *ftp.ServerConn
}

func NewFTPSClient(cfg *config.ServerConfig) *FTPSClient {
	return &FTPSClient{
		config: cfg,
	}
}

func (c *FTPSClient) Connect() error {
	addr := fmt.Sprintf("%s:%d", c.config.Host, c.config.Port)

	dialOptions := []ftp.DialOption{
		ftp.DialWithTimeout(30 * time.Second),
		ftp.DialWithTLS(&tls.Config{
			InsecureSkipVerify: false,
			MinVersion:         tls.VersionTLS12,
		}),
	}

	if c.config.TransferMode == config.ModeActive {
		dialOptions = append(dialOptions, ftp.DialWithDisabledEPSV(true))
	}

	conn, err := ftp.Dial(addr, dialOptions...)
	if err != nil {
		return fmt.Errorf("failed to connect to FTPS server: %w", err)
	}

	if err := conn.Login(c.config.Username, c.config.Password); err != nil {
		conn.Quit()
		return fmt.Errorf("failed to login: %w", err)
	}

	c.conn = conn
	logger.Info("Connected to FTPS server %s", c.config.Name)
	return nil
}

func (c *FTPSClient) Disconnect() error {
	if c.conn != nil {
		if err := c.conn.Quit(); err != nil {
			return fmt.Errorf("failed to disconnect: %w", err)
		}
		c.conn = nil
		logger.Info("Disconnected from FTPS server %s", c.config.Name)
	}
	return nil
}

func (c *FTPSClient) UploadFile(localPath string, remotePath string, resume bool) error {
	if c.conn == nil {
		if err := c.Connect(); err != nil {
			return err
		}
	}

	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	remoteDir := filepath.Dir(remotePath)
	if remoteDir != "." && remoteDir != "/" {
		if err := c.ensureRemoteDir(remoteDir); err != nil {
			return fmt.Errorf("failed to create remote directory: %w", err)
		}
	}

	var startPos int64 = 0
	if resume {
		remoteSize, err := c.conn.FileSize(remotePath)
		if err == nil && remoteSize > 0 && remoteSize < fileInfo.Size() {
			startPos = remoteSize
			logger.Info("Resuming upload from byte %d for file %s", startPos, localPath)
		}
	}

	if startPos > 0 {
		if _, err := file.Seek(startPos, io.SeekStart); err != nil {
			return fmt.Errorf("failed to seek file: %w", err)
		}
	}

	logger.Info("Uploading file %s to %s (size: %d bytes)", localPath, remotePath, fileInfo.Size())

	if startPos > 0 {
		if err := c.conn.StorFrom(remotePath, file, uint64(startPos)); err != nil {
			return fmt.Errorf("failed to resume upload: %w", err)
		}
	} else {
		if err := c.conn.Stor(remotePath, file); err != nil {
			return fmt.Errorf("failed to upload file: %w", err)
		}
	}

	logger.Info("Successfully uploaded file %s to server %s", localPath, c.config.Name)
	return nil
}

func (c *FTPSClient) ensureRemoteDir(path string) error {
	parts := splitPath(path)
	currentPath := ""

	for _, part := range parts {
		if part == "" {
			continue
		}

		if currentPath == "" {
			currentPath = part
		} else {
			currentPath = currentPath + "/" + part
		}

		if err := c.conn.MakeDir(currentPath); err != nil {
			if !isFileExistsError(err) {
				return err
			}
		}
	}

	return nil
}

func splitPath(path string) []string {
	if path == "" || path == "/" {
		return []string{}
	}

	cleaned := filepath.ToSlash(filepath.Clean(path))
	if cleaned[0] == '/' {
		cleaned = cleaned[1:]
	}

	return filepath.SplitList(cleaned)
}

func isFileExistsError(err error) bool {
	return err != nil && (err.Error() == "550 File exists" || err.Error() == "550 Directory already exists")
}

func (c *FTPSClient) GetProtocol() config.Protocol {
	return config.ProtocolFTPS
}
