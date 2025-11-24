package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Protocol string

const (
	ProtocolFTPS Protocol = "ftps"
	ProtocolSFTP Protocol = "sftp"
)

type TransferMode string

const (
	ModePassive TransferMode = "passive"
	ModeActive  TransferMode = "active"
)

type ServerConfig struct {
	Name         string       `json:"name"`
	Host         string       `json:"host"`
	Port         int          `json:"port"`
	Protocol     Protocol     `json:"protocol"`
	Username     string       `json:"username"`
	Password     string       `json:"password"`
	TransferMode TransferMode `json:"transfer_mode"`
	RemotePath   string       `json:"remote_path"`
	Enabled      bool         `json:"enabled"`
}

type WatchConfig struct {
	Path              string `json:"path"`
	DebounceSeconds   int    `json:"debounce_seconds"`
	FileExtensions    []string `json:"file_extensions"`
}

type PerformanceConfig struct {
	MaxWorkers           int    `json:"max_workers"`
	ChunkSizeMB          int    `json:"chunk_size_mb"`
	BufferSizeKB         int    `json:"buffer_size_kb"`
	EnableCompression    bool   `json:"enable_compression"`
	CompressionLevel     int    `json:"compression_level"`
	ConnectionPoolSize   int    `json:"connection_pool_size"`
	EnableDedupe         bool   `json:"enable_dedupe"`
	MaxBandwidthMBps     int    `json:"max_bandwidth_mbps"`
	SmallFileBatchSizeKB int    `json:"small_file_batch_size_kb"`
	EnableMultiConn      bool   `json:"enable_multi_conn"`
	MultiConnThreads     int    `json:"multi_conn_threads"`
	EnableVerification   bool   `json:"enable_verification"`
	VerificationMethod   string `json:"verification_method"`
}

type AppConfig struct {
	Servers          []ServerConfig     `json:"servers"`
	WatchFolders     []WatchConfig      `json:"watch_folders"`
	Performance      PerformanceConfig  `json:"performance"`
	WebServerPort    int                `json:"web_server_port"`
	LogLevel         string             `json:"log_level"`
	AutoStart        bool               `json:"auto_start"`
	AutoLogin        bool               `json:"auto_login"`
	MaxRetries       int                `json:"max_retries"`
	RetryInterval    int                `json:"retry_interval_seconds"`
}

type Config struct {
	App AppConfig `json:"app"`
}

var (
	defaultConfig = Config{
		App: AppConfig{
			Servers: []ServerConfig{
				{
					Name:         "Default Server",
					Host:         "localhost",
					Port:         21,
					Protocol:     ProtocolFTPS,
					TransferMode: ModePassive,
					RemotePath:   "/uploads",
					Enabled:      false,
				},
			},
			WatchFolders: []WatchConfig{
				{
					Path:            "./watch",
					DebounceSeconds: 30,
					FileExtensions:  []string{".log", ".dat", ".txt"},
				},
			},
			Performance: PerformanceConfig{
				MaxWorkers:           10,
				ChunkSizeMB:          10,
				BufferSizeKB:         128,
				EnableCompression:    false,
				CompressionLevel:     6,
				ConnectionPoolSize:   5,
				EnableDedupe:         true,
				MaxBandwidthMBps:     0,
				SmallFileBatchSizeKB: 1024,
				EnableMultiConn:      false,
				MultiConnThreads:     4,
				EnableVerification:   true,
				VerificationMethod:   "size",
			},
			WebServerPort: 8080,
			LogLevel:      "info",
			AutoStart:     false,
			AutoLogin:     false,
			MaxRetries:    3,
			RetryInterval: 60,
		},
	}
)

func GetConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".satlogagent")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(configDir, "config.json"), nil
}

func Load() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		config := defaultConfig
		if err := Save(&config); err != nil {
			return nil, fmt.Errorf("failed to save default config: %w", err)
		}
		return &config, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply default values for performance config if not set
	applyDefaults(&config)

	return &config, nil
}

func applyDefaults(config *Config) {
	perf := &config.App.Performance

	if perf.MaxWorkers == 0 {
		perf.MaxWorkers = defaultConfig.App.Performance.MaxWorkers
	}
	if perf.ChunkSizeMB == 0 {
		perf.ChunkSizeMB = defaultConfig.App.Performance.ChunkSizeMB
	}
	if perf.BufferSizeKB == 0 {
		perf.BufferSizeKB = defaultConfig.App.Performance.BufferSizeKB
	}
	if perf.CompressionLevel == 0 {
		perf.CompressionLevel = defaultConfig.App.Performance.CompressionLevel
	}
	if perf.ConnectionPoolSize == 0 {
		perf.ConnectionPoolSize = defaultConfig.App.Performance.ConnectionPoolSize
	}
	if perf.VerificationMethod == "" {
		perf.VerificationMethod = defaultConfig.App.Performance.VerificationMethod
		perf.EnableVerification = defaultConfig.App.Performance.EnableVerification
	}

	// Apply default watch folders if empty
	if len(config.App.WatchFolders) == 0 {
		config.App.WatchFolders = defaultConfig.App.WatchFolders
	}
}

func Save(config *Config) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
