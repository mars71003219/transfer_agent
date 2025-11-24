package transfer

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"satlogagent/internal/config"
	"satlogagent/internal/logger"
)

type OptimizedTransferManager struct {
	config          *config.Config
	serverConfigs   map[string]*config.ServerConfig
	connectionPool  *ConnectionPool
	priorityQueue   *PriorityQueue
	dedupeManager   *DedupeManager
	statusMap       map[string]*TransferStatus
	statusMutex     sync.RWMutex
	maxRetries      int
	retryInterval   time.Duration
	activeTransfers sync.WaitGroup
	stopChan        chan struct{}
	workerCount     int
	rateLimiter     *RateLimiter
}

func NewOptimizedTransferManager(cfg *config.Config) (*OptimizedTransferManager, error) {
	dedupeManager, err := NewDedupeManager()
	if err != nil {
		logger.Warn("Failed to initialize dedupe manager: %v", err)
		dedupeManager = nil
	}

	serverConfigs := make(map[string]*config.ServerConfig)
	for i, serverCfg := range cfg.App.Servers {
		if serverCfg.Enabled {
			serverConfigs[serverCfg.Name] = &cfg.App.Servers[i]
		}
	}

	tm := &OptimizedTransferManager{
		config:         cfg,
		serverConfigs:  serverConfigs,
		connectionPool: NewConnectionPool(cfg.App.Performance.ConnectionPoolSize),
		priorityQueue:  NewPriorityQueue(),
		dedupeManager:  dedupeManager,
		statusMap:      make(map[string]*TransferStatus),
		maxRetries:     cfg.App.MaxRetries,
		retryInterval:  time.Duration(cfg.App.RetryInterval) * time.Second,
		stopChan:       make(chan struct{}),
		workerCount:    cfg.App.Performance.MaxWorkers,
		rateLimiter:    NewRateLimiter(cfg.App.Performance.MaxBandwidthMBps),
	}

	return tm, nil
}

func (tm *OptimizedTransferManager) Start() {
	logger.Info("Starting Optimized Transfer Manager with %d workers and %d servers",
		tm.workerCount, len(tm.serverConfigs))

	tm.connectionPool.StartMaintenance(5*time.Minute, 10*time.Minute)

	for i := 0; i < tm.workerCount; i++ {
		go tm.worker(i)
	}

	if tm.dedupeManager != nil {
		go func() {
			ticker := time.NewTicker(24 * time.Hour)
			for range ticker.C {
				tm.dedupeManager.CleanOldEntries(30)
			}
		}()
	}
}

func (tm *OptimizedTransferManager) Stop() {
	logger.Info("Stopping Optimized Transfer Manager")
	close(tm.stopChan)

	tm.activeTransfers.Wait()

	tm.connectionPool.CloseAll()
}

func (tm *OptimizedTransferManager) worker(id int) {
	logger.Debug("Worker %d started", id)

	for {
		select {
		case <-tm.stopChan:
			logger.Debug("Worker %d stopping", id)
			return
		default:
			job := tm.priorityQueue.Dequeue()
			if job == nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			tm.activeTransfers.Add(1)
			tm.processJobOptimized(job, id)
			tm.activeTransfers.Done()
		}
	}
}

func (tm *OptimizedTransferManager) processJobOptimized(job *TransferJob, workerID int) {
	fileName := filepath.Base(job.LocalPath)

	if tm.config.App.Performance.EnableDedupe && tm.dedupeManager != nil {
		alreadyUploaded, err := tm.dedupeManager.IsAlreadyUploaded(job.LocalPath)
		if err == nil && alreadyUploaded {
			logger.Info("File %s already uploaded (dedupe), skipping", fileName)
			return
		}
	}

	fileInfo, err := os.Stat(job.LocalPath)
	if err != nil {
		logger.Error("Failed to stat file %s: %v", job.LocalPath, err)
		return
	}

	filePathToUpload := job.LocalPath
	needsCleanup := false

	if tm.config.App.Performance.EnableCompression && shouldCompress(fileInfo.Size()) {
		compressedPath, err := CompressFile(job.LocalPath, tm.config.App.Performance.CompressionLevel)
		if err != nil {
			logger.Warn("Failed to compress file %s: %v, uploading uncompressed", fileName, err)
		} else {
			ratio, _ := GetCompressionRatio(job.LocalPath, compressedPath)
			if ratio > 10 {
				logger.Info("Compressed %s: %.2f%% size reduction", fileName, ratio)
				filePathToUpload = compressedPath
				needsCleanup = true
			} else {
				logger.Debug("Compression not beneficial for %s (%.2f%%), using original", fileName, ratio)
				os.Remove(compressedPath)
			}
		}
	}

	var serversToUse []string
	if len(job.Servers) > 0 {
		serversToUse = job.Servers
	} else {
		for name := range tm.serverConfigs {
			serversToUse = append(serversToUse, name)
		}
	}

	var wg sync.WaitGroup
	for _, serverName := range serversToUse {
		serverCfg, exists := tm.serverConfigs[serverName]
		if !exists {
			logger.Warn("Server %s not found or not enabled", serverName)
			continue
		}

		wg.Add(1)
		go func(srvName string, srvCfg *config.ServerConfig) {
			defer wg.Done()

			statusKey := fmt.Sprintf("%s-%s", fileName, srvName)
			tm.setStatus(statusKey, &TransferStatus{
				FileName:  fileName,
				Server:    srvName,
				Status:    "uploading",
				Progress:  0,
				StartTime: time.Now(),
			})

			err := tm.uploadWithPooledConnection(srvName, srvCfg, filePathToUpload, job.RemotePath)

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
				logger.Info("Successfully uploaded %s to server %s", fileName, srvName)
				tm.setStatus(statusKey, &TransferStatus{
					FileName:      fileName,
					Server:        srvName,
					Status:        "completed",
					Progress:      100,
					CompletedTime: time.Now(),
				})
			}
		}(serverName, serverCfg)
	}

	wg.Wait()

	if needsCleanup {
		os.Remove(filePathToUpload)
	}

	if tm.config.App.Performance.EnableDedupe && tm.dedupeManager != nil {
		if err := tm.dedupeManager.MarkAsUploaded(job.LocalPath); err != nil {
			logger.Warn("Failed to mark file as uploaded in dedupe: %v", err)
		}
	}

	logger.Info("Worker %d completed transfer job for file: %s", workerID, fileName)
}

func (tm *OptimizedTransferManager) uploadWithPooledConnection(serverName string, serverCfg *config.ServerConfig, localPath, remotePath string) error {
	var lastErr error

	for attempt := 0; attempt <= tm.maxRetries; attempt++ {
		if attempt > 0 {
			logger.Info("Retry attempt %d/%d for file %s", attempt, tm.maxRetries, localPath)
			time.Sleep(tm.retryInterval)
		}

		client, err := tm.connectionPool.Get(serverName, serverCfg)
		if err != nil {
			lastErr = fmt.Errorf("failed to get connection: %w", err)
			continue
		}

		resume := attempt > 0

		err = client.UploadFile(localPath, remotePath, resume)

		tm.connectionPool.Release(serverName, client)

		if err == nil {
			return nil
		}

		lastErr = err
		logger.Warn("Upload attempt %d failed: %v", attempt+1, err)
	}

	return fmt.Errorf("failed after %d attempts: %w", tm.maxRetries+1, lastErr)
}

func (tm *OptimizedTransferManager) QueueTransferWithPriority(localPath string, remotePath string, servers []string, priority Priority) {
	job := &TransferJob{
		LocalPath:  localPath,
		RemotePath: remotePath,
		Servers:    servers,
	}

	tm.priorityQueue.Enqueue(job, priority)
	logger.Info("Queued file for transfer: %s (priority: %d, queue size: %d)", localPath, priority, tm.priorityQueue.Size())
}

func (tm *OptimizedTransferManager) QueueTransfer(localPath string, remotePath string, servers []string) {
	fileInfo, err := os.Stat(localPath)
	var priority Priority = PriorityNormal

	if err == nil {
		priority = DeterminePriority(fileInfo.Size())
	}

	tm.QueueTransferWithPriority(localPath, remotePath, servers, priority)
}

func (tm *OptimizedTransferManager) setStatus(key string, status *TransferStatus) {
	tm.statusMutex.Lock()
	defer tm.statusMutex.Unlock()
	tm.statusMap[key] = status
}

func (tm *OptimizedTransferManager) GetStatus(key string) *TransferStatus {
	tm.statusMutex.RLock()
	defer tm.statusMutex.RUnlock()
	return tm.statusMap[key]
}

func (tm *OptimizedTransferManager) GetAllStatuses() map[string]*TransferStatus {
	tm.statusMutex.RLock()
	defer tm.statusMutex.RUnlock()

	result := make(map[string]*TransferStatus)
	for k, v := range tm.statusMap {
		result[k] = v
	}

	return result
}

func (tm *OptimizedTransferManager) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})

	stats["queue_size"] = tm.priorityQueue.Size()
	stats["worker_count"] = tm.workerCount
	stats["connection_pool"] = tm.connectionPool.GetStats()

	if tm.dedupeManager != nil {
		stats["dedupe"] = tm.dedupeManager.GetStats()
	}

	return stats
}

func shouldCompress(fileSize int64) bool {
	sizeMB := fileSize / 1024 / 1024

	if sizeMB < 1 {
		return false
	}

	if sizeMB > 100 {
		return true
	}

	return sizeMB > 5
}
