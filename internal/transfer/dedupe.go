package transfer

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type FileHash struct {
	FilePath     string    `json:"file_path"`
	Hash         string    `json:"hash"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	Uploaded     time.Time `json:"uploaded"`
}

type DedupeManager struct {
	hashes   map[string]*FileHash
	mu       sync.RWMutex
	dataFile string
}

func NewDedupeManager() (*DedupeManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	dataDir := filepath.Join(homeDir, ".satlogagent")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	dataFile := filepath.Join(dataDir, "dedupe.json")

	dm := &DedupeManager{
		hashes:   make(map[string]*FileHash),
		dataFile: dataFile,
	}

	if err := dm.load(); err != nil {
		return nil, err
	}

	return dm, nil
}

func (dm *DedupeManager) load() error {
	if _, err := os.Stat(dm.dataFile); os.IsNotExist(err) {
		return nil
	}

	data, err := os.ReadFile(dm.dataFile)
	if err != nil {
		return fmt.Errorf("failed to read dedupe file: %w", err)
	}

	var hashes []*FileHash
	if err := json.Unmarshal(data, &hashes); err != nil {
		return fmt.Errorf("failed to parse dedupe file: %w", err)
	}

	for _, hash := range hashes {
		dm.hashes[hash.Hash] = hash
	}

	return nil
}

func (dm *DedupeManager) save() error {
	hashes := make([]*FileHash, 0, len(dm.hashes))
	for _, hash := range dm.hashes {
		hashes = append(hashes, hash)
	}

	data, err := json.MarshalIndent(hashes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal dedupe data: %w", err)
	}

	if err := os.WriteFile(dm.dataFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write dedupe file: %w", err)
	}

	return nil
}

func (dm *DedupeManager) CalculateHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to calculate hash: %w", err)
	}

	hashBytes := hash.Sum(nil)
	return hex.EncodeToString(hashBytes), nil
}

func (dm *DedupeManager) IsAlreadyUploaded(filePath string) (bool, error) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return false, err
	}

	hash, err := dm.CalculateHash(filePath)
	if err != nil {
		return false, err
	}

	if existingHash, exists := dm.hashes[hash]; exists {
		if existingHash.Size == fileInfo.Size() {
			return true, nil
		}
	}

	return false, nil
}

func (dm *DedupeManager) MarkAsUploaded(filePath string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	hash, err := dm.CalculateHash(filePath)
	if err != nil {
		return err
	}

	dm.hashes[hash] = &FileHash{
		FilePath:     filePath,
		Hash:         hash,
		Size:         fileInfo.Size(),
		LastModified: fileInfo.ModTime(),
		Uploaded:     time.Now(),
	}

	return dm.save()
}

func (dm *DedupeManager) CleanOldEntries(daysOld int) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	cutoff := time.Now().AddDate(0, 0, -daysOld)

	for hash, fileHash := range dm.hashes {
		if fileHash.Uploaded.Before(cutoff) {
			delete(dm.hashes, hash)
		}
	}

	dm.save()
}

func (dm *DedupeManager) GetStats() map[string]interface{} {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	totalSize := int64(0)
	for _, hash := range dm.hashes {
		totalSize += hash.Size
	}

	return map[string]interface{}{
		"total_entries": len(dm.hashes),
		"total_size_mb": totalSize / 1024 / 1024,
	}
}
