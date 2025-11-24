package watcher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"satlogagent/internal/config"
	"satlogagent/internal/logger"
	"satlogagent/internal/transfer"
)

type FileWatcher struct {
	config          *config.Config
	transferManager transfer.ITransferManager
	watcher         *fsnotify.Watcher
	debounceTimers  map[string]*time.Timer
	fileSizes       map[string]int64
	mutex           sync.Mutex
	stopChan        chan struct{}
}

func NewFileWatcher(cfg *config.Config, tm transfer.ITransferManager) (*FileWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create file watcher: %w", err)
	}

	fw := &FileWatcher{
		config:          cfg,
		transferManager: tm,
		watcher:         watcher,
		debounceTimers:  make(map[string]*time.Timer),
		fileSizes:       make(map[string]int64),
		stopChan:        make(chan struct{}),
	}

	return fw, nil
}

func (fw *FileWatcher) Start() error {
	for _, watchCfg := range fw.config.App.WatchFolders {
		absPath, err := filepath.Abs(watchCfg.Path)
		if err != nil {
			logger.Error("Failed to get absolute path for %s: %v", watchCfg.Path, err)
			continue
		}

		if err := os.MkdirAll(absPath, 0755); err != nil {
			logger.Error("Failed to create watch directory %s: %v", absPath, err)
			continue
		}

		if err := fw.watcher.Add(absPath); err != nil {
			logger.Error("Failed to watch directory %s: %v", absPath, err)
			continue
		}

		logger.Info("Watching directory: %s", absPath)
	}

	go fw.watchLoop()

	return nil
}

func (fw *FileWatcher) Stop() {
	logger.Info("Stopping File Watcher")
	close(fw.stopChan)

	fw.mutex.Lock()
	for _, timer := range fw.debounceTimers {
		timer.Stop()
	}
	fw.mutex.Unlock()

	if fw.watcher != nil {
		fw.watcher.Close()
	}
}

func (fw *FileWatcher) watchLoop() {
	for {
		select {
		case event, ok := <-fw.watcher.Events:
			if !ok {
				return
			}

			if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
				fw.handleFileEvent(event.Name)
			}

		case err, ok := <-fw.watcher.Errors:
			if !ok {
				return
			}
			logger.Error("File watcher error: %v", err)

		case <-fw.stopChan:
			return
		}
	}
}

func (fw *FileWatcher) handleFileEvent(filePath string) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if !os.IsNotExist(err) {
			logger.Error("Failed to stat file %s: %v", filePath, err)
		}
		return
	}

	if fileInfo.IsDir() {
		return
	}

	watchCfg := fw.getWatchConfigForPath(filePath)
	if watchCfg == nil {
		return
	}

	if !fw.shouldProcessFile(filePath, watchCfg) {
		return
	}

	fw.mutex.Lock()
	defer fw.mutex.Unlock()

	if timer, exists := fw.debounceTimers[filePath]; exists {
		timer.Stop()
	}

	debounceDuration := time.Duration(watchCfg.DebounceSeconds) * time.Second
	fw.debounceTimers[filePath] = time.AfterFunc(debounceDuration, func() {
		fw.processFile(filePath, watchCfg)
	})

	logger.Debug("File event detected: %s (debounce: %d seconds)", filePath, watchCfg.DebounceSeconds)
}

func (fw *FileWatcher) processFile(filePath string, watchCfg *config.WatchConfig) {
	fw.mutex.Lock()
	delete(fw.debounceTimers, filePath)
	fw.mutex.Unlock()

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		logger.Error("Failed to stat file before transfer %s: %v", filePath, err)
		return
	}

	fw.mutex.Lock()
	lastSize, exists := fw.fileSizes[filePath]
	currentSize := fileInfo.Size()
	fw.fileSizes[filePath] = currentSize
	fw.mutex.Unlock()

	if exists && lastSize == currentSize {
		logger.Info("File %s is stable (size: %d bytes), initiating transfer", filePath, currentSize)

		fileName := filepath.Base(filePath)
		remotePath := filepath.Join("/", fileName)

		fw.transferManager.QueueTransfer(filePath, remotePath, nil)

		fw.mutex.Lock()
		delete(fw.fileSizes, filePath)
		fw.mutex.Unlock()
	} else {
		logger.Debug("File %s is still being written (size changed: %d -> %d), waiting...", filePath, lastSize, currentSize)

		debounceDuration := time.Duration(watchCfg.DebounceSeconds) * time.Second
		fw.mutex.Lock()
		fw.debounceTimers[filePath] = time.AfterFunc(debounceDuration, func() {
			fw.processFile(filePath, watchCfg)
		})
		fw.mutex.Unlock()
	}
}

func (fw *FileWatcher) getWatchConfigForPath(filePath string) *config.WatchConfig {
	for _, watchCfg := range fw.config.App.WatchFolders {
		absPath, err := filepath.Abs(watchCfg.Path)
		if err != nil {
			continue
		}

		dirPath := filepath.Dir(filePath)
		if dirPath == absPath {
			return &watchCfg
		}
	}

	return nil
}

func (fw *FileWatcher) shouldProcessFile(filePath string, watchCfg *config.WatchConfig) bool {
	if len(watchCfg.FileExtensions) == 0 {
		return true
	}

	ext := strings.ToLower(filepath.Ext(filePath))

	for _, allowedExt := range watchCfg.FileExtensions {
		if strings.ToLower(allowedExt) == ext {
			return true
		}
	}

	return false
}
