package metadata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type TransferMode string

const (
	ModeRealtime TransferMode = "realtime"
	ModeBatch    TransferMode = "batch"
)

type Priority string

const (
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

type FileMetadata struct {
	FileInfo      FileInfo      `json:"file_info"`
	TransferInfo  TransferInfo  `json:"transfer_info"`
	SecurityInfo  SecurityInfo  `json:"security_info"`
	SystemInfo    SystemInfo    `json:"system_info"`
}

type FileInfo struct {
	OriginalName string    `json:"original_name"`
	OriginalPath string    `json:"original_path"`
	Size         int64     `json:"size"`
	Extension    string    `json:"extension"`
	CreatedAt    time.Time `json:"created_at"`
	ModifiedAt   time.Time `json:"modified_at"`
}

type TransferInfo struct {
	TransferID    string       `json:"transfer_id"`
	Mode          TransferMode `json:"mode"`
	Priority      Priority     `json:"priority"`
	ScheduledTime time.Time    `json:"scheduled_time,omitempty"`
	StartTime     time.Time    `json:"start_time"`
	Protocol      string       `json:"protocol"`
	Compressed    bool         `json:"compressed"`
	Encrypted     bool         `json:"encrypted"`
}

type SecurityInfo struct {
	Checksum       string `json:"checksum"`
	ChecksumMethod string `json:"checksum_method"`
	Signature      string `json:"signature,omitempty"`
}

type SystemInfo struct {
	Hostname      string `json:"hostname"`
	AgentVersion  string `json:"agent_version"`
	SourceSystem  string `json:"source_system"`
	TargetServers []string `json:"target_servers"`
}

func CreateMetadata(filePath string, mode TransferMode, priority Priority, protocol string) (*FileMetadata, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	hostname, _ := os.Hostname()

	metadata := &FileMetadata{
		FileInfo: FileInfo{
			OriginalName: filepath.Base(filePath),
			OriginalPath: filePath,
			Size:         fileInfo.Size(),
			Extension:    filepath.Ext(filePath),
			CreatedAt:    fileInfo.ModTime(),
			ModifiedAt:   fileInfo.ModTime(),
		},
		TransferInfo: TransferInfo{
			TransferID: generateTransferID(),
			Mode:       mode,
			Priority:   priority,
			StartTime:  time.Now(),
			Protocol:   protocol,
			Compressed: false,
			Encrypted:  true,
		},
		SecurityInfo: SecurityInfo{
			ChecksumMethod: "sha256",
		},
		SystemInfo: SystemInfo{
			Hostname:     hostname,
			AgentVersion: "1.0.0",
			SourceSystem: "SatLogAgent",
		},
	}

	return metadata, nil
}

func (m *FileMetadata) SetChecksum(checksum string, method string) {
	m.SecurityInfo.Checksum = checksum
	m.SecurityInfo.ChecksumMethod = method
}

func (m *FileMetadata) SetCompressed(compressed bool) {
	m.TransferInfo.Compressed = compressed
}

func (m *FileMetadata) SetTargetServers(servers []string) {
	m.SystemInfo.TargetServers = servers
}

func (m *FileMetadata) ToJSON() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

func (m *FileMetadata) SaveToFile(metadataPath string) error {
	data, err := m.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(metadataPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write metadata file: %w", err)
	}

	return nil
}

func LoadFromFile(metadataPath string) (*FileMetadata, error) {
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file: %w", err)
	}

	var metadata FileMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &metadata, nil
}

func generateTransferID() string {
	return fmt.Sprintf("TXN-%d", time.Now().UnixNano())
}

func GetMetadataPath(filePath string) string {
	return filePath + ".metadata.json"
}
