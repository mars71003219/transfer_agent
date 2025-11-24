package transfer

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"satlogagent/internal/config"
	"satlogagent/internal/logger"
)

type TransferClient interface {
	Connect() error
	Disconnect() error
	UploadFile(localPath string, remotePath string, resume bool) error
	GetProtocol() config.Protocol
}

type TransferStatus struct {
	FileName      string
	Server        string
	Status        string
	Progress      int
	Error         string
	StartTime     time.Time
	CompletedTime time.Time
}

type TransferManager struct {
	config          *config.Config
	clients         map[string]TransferClient
	transferQueue   chan *TransferJob
	statusMap       map[string]*TransferStatus
	statusMutex     sync.RWMutex
	maxRetries      int
	retryInterval   time.Duration
	activeTransfers sync.WaitGroup
	stopChan        chan struct{}
}

type TransferJob struct {
	LocalPath  string
	RemotePath string
	Servers    []string
}

func NewTransferManager(cfg *config.Config) *TransferManager {
	tm := &TransferManager{
		config:        cfg,
		clients:       make(map[string]TransferClient),
		transferQueue: make(chan *TransferJob, 100),
		statusMap:     make(map[string]*TransferStatus),
		maxRetries:    cfg.App.MaxRetries,
		retryInterval: time.Duration(cfg.App.RetryInterval) * time.Second,
		stopChan:      make(chan struct{}),
	}

	for _, serverCfg := range cfg.App.Servers {
		if !serverCfg.Enabled {
			continue
		}

		var client TransferClient
		if serverCfg.Protocol == config.ProtocolFTPS {
			client = NewFTPSClient(&serverCfg)
		} else if serverCfg.Protocol == config.ProtocolSFTP {
			client = NewSFTPClient(&serverCfg)
		}

		if client != nil {
			tm.clients[serverCfg.Name] = client
		}
	}

	return tm
}

func (tm *TransferManager) Start() {
	logger.Info("Starting Transfer Manager with %d servers", len(tm.clients))

	for i := 0; i < 3; i++ {
		go tm.worker()
	}
}

func (tm *TransferManager) Stop() {
	logger.Info("Stopping Transfer Manager")
	close(tm.stopChan)
	close(tm.transferQueue)

	tm.activeTransfers.Wait()

	for name, client := range tm.clients {
		if err := client.Disconnect(); err != nil {
			logger.Error("Failed to disconnect from server %s: %v", name, err)
		}
	}
}

func (tm *TransferManager) worker() {
	for {
		select {
		case job, ok := <-tm.transferQueue:
			if !ok {
				return
			}
			tm.activeTransfers.Add(1)
			tm.processJob(job)
			tm.activeTransfers.Done()

		case <-tm.stopChan:
			return
		}
	}
}

func (tm *TransferManager) processJob(job *TransferJob) {
	fileName := filepath.Base(job.LocalPath)

	var serversToUse []string
	if len(job.Servers) > 0 {
		serversToUse = job.Servers
	} else {
		for name := range tm.clients {
			serversToUse = append(serversToUse, name)
		}
	}

	var wg sync.WaitGroup
	for _, serverName := range serversToUse {
		client, exists := tm.clients[serverName]
		if !exists {
			logger.Warn("Server %s not found or not enabled", serverName)
			continue
		}

		wg.Add(1)
		go func(srvName string, cli TransferClient) {
			defer wg.Done()

			statusKey := fmt.Sprintf("%s-%s", fileName, srvName)
			tm.setStatus(statusKey, &TransferStatus{
				FileName:  fileName,
				Server:    srvName,
				Status:    "uploading",
				Progress:  0,
				StartTime: time.Now(),
			})

			err := tm.uploadWithRetry(cli, job.LocalPath, job.RemotePath)

			if err != nil {
				logger.Error("Failed to upload %s to server %s: %v", fileName, srvName, err)
				tm.setStatus(statusKey, &TransferStatus{
					FileName:      fileName,
					Server:        srvName,
					Status:        "failed",
					Error:         err.Error(),
					CompletedTime: time.Now(),
				})
			} else {
				tm.setStatus(statusKey, &TransferStatus{
					FileName:      fileName,
					Server:        srvName,
					Status:        "completed",
					Progress:      100,
					CompletedTime: time.Now(),
				})
			}
		}(serverName, client)
	}

	wg.Wait()
	logger.Info("Completed transfer job for file: %s", fileName)
}

func (tm *TransferManager) uploadWithRetry(client TransferClient, localPath, remotePath string) error {
	var lastErr error

	for attempt := 0; attempt <= tm.maxRetries; attempt++ {
		if attempt > 0 {
			logger.Info("Retry attempt %d/%d for file %s", attempt, tm.maxRetries, localPath)
			time.Sleep(tm.retryInterval)
		}

		resume := attempt > 0

		err := client.UploadFile(localPath, remotePath, resume)
		if err == nil {
			return nil
		}

		lastErr = err
		logger.Warn("Upload attempt %d failed: %v", attempt+1, err)
	}

	return fmt.Errorf("failed after %d attempts: %w", tm.maxRetries+1, lastErr)
}

func (tm *TransferManager) QueueTransfer(localPath string, remotePath string, servers []string) {
	job := &TransferJob{
		LocalPath:  localPath,
		RemotePath: remotePath,
		Servers:    servers,
	}

	select {
	case tm.transferQueue <- job:
		logger.Info("Queued file for transfer: %s", localPath)
	default:
		logger.Error("Transfer queue is full, dropping job for: %s", localPath)
	}
}

func (tm *TransferManager) setStatus(key string, status *TransferStatus) {
	tm.statusMutex.Lock()
	defer tm.statusMutex.Unlock()
	tm.statusMap[key] = status
}

func (tm *TransferManager) GetStatus(key string) *TransferStatus {
	tm.statusMutex.RLock()
	defer tm.statusMutex.RUnlock()
	return tm.statusMap[key]
}

func (tm *TransferManager) GetAllStatuses() map[string]*TransferStatus {
	tm.statusMutex.RLock()
	defer tm.statusMutex.RUnlock()

	result := make(map[string]*TransferStatus)
	for k, v := range tm.statusMap {
		result[k] = v
	}

	return result
}
