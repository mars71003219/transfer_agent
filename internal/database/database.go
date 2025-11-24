package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type TransferRecord struct {
	ID              int64
	TransferID      string
	FileName        string
	FilePath        string
	FileSize        int64
	ServerName      string
	Protocol        string
	Status          string
	Mode            string
	Priority        string
	Checksum        string
	ChecksumMethod  string
	Compressed      bool
	StartTime       time.Time
	CompletedTime   time.Time
	Duration        int64
	ErrorMessage    string
	RetryCount      int
}

type Database struct {
	db *sql.DB
}

func NewDatabase() (*Database, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	dbDir := filepath.Join(homeDir, ".satlogagent")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	dbPath := filepath.Join(dbDir, "transfers.db")

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	database := &Database{db: db}

	if err := database.createTables(); err != nil {
		db.Close()
		return nil, err
	}

	return database, nil
}

func (d *Database) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS transfers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		transfer_id TEXT NOT NULL,
		file_name TEXT NOT NULL,
		file_path TEXT NOT NULL,
		file_size INTEGER NOT NULL,
		server_name TEXT NOT NULL,
		protocol TEXT NOT NULL,
		status TEXT NOT NULL,
		mode TEXT NOT NULL,
		priority TEXT NOT NULL,
		checksum TEXT,
		checksum_method TEXT,
		compressed INTEGER DEFAULT 0,
		start_time DATETIME NOT NULL,
		completed_time DATETIME,
		duration INTEGER,
		error_message TEXT,
		retry_count INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_transfer_id ON transfers(transfer_id);
	CREATE INDEX IF NOT EXISTS idx_status ON transfers(status);
	CREATE INDEX IF NOT EXISTS idx_server_name ON transfers(server_name);
	CREATE INDEX IF NOT EXISTS idx_start_time ON transfers(start_time);
	`

	_, err := d.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

func (d *Database) InsertTransfer(record *TransferRecord) (int64, error) {
	query := `
		INSERT INTO transfers (
			transfer_id, file_name, file_path, file_size, server_name,
			protocol, status, mode, priority, checksum, checksum_method,
			compressed, start_time, completed_time, duration, error_message, retry_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := d.db.Exec(query,
		record.TransferID, record.FileName, record.FilePath, record.FileSize,
		record.ServerName, record.Protocol, record.Status, record.Mode,
		record.Priority, record.Checksum, record.ChecksumMethod,
		record.Compressed, record.StartTime, record.CompletedTime,
		record.Duration, record.ErrorMessage, record.RetryCount,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to insert transfer: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}

	return id, nil
}

func (d *Database) UpdateTransferStatus(transferID string, serverName string, status string, completedTime time.Time, duration int64, errorMsg string) error {
	query := `
		UPDATE transfers
		SET status = ?, completed_time = ?, duration = ?, error_message = ?
		WHERE transfer_id = ? AND server_name = ?
	`

	_, err := d.db.Exec(query, status, completedTime, duration, errorMsg, transferID, serverName)
	if err != nil {
		return fmt.Errorf("failed to update transfer status: %w", err)
	}

	return nil
}

func (d *Database) GetTransfersByStatus(status string, limit int) ([]*TransferRecord, error) {
	query := `
		SELECT id, transfer_id, file_name, file_path, file_size, server_name,
		       protocol, status, mode, priority, checksum, checksum_method,
		       compressed, start_time, completed_time, duration, error_message, retry_count
		FROM transfers
		WHERE status = ?
		ORDER BY start_time DESC
		LIMIT ?
	`

	rows, err := d.db.Query(query, status, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query transfers: %w", err)
	}
	defer rows.Close()

	var records []*TransferRecord
	for rows.Next() {
		record := &TransferRecord{}
		err := rows.Scan(
			&record.ID, &record.TransferID, &record.FileName, &record.FilePath,
			&record.FileSize, &record.ServerName, &record.Protocol, &record.Status,
			&record.Mode, &record.Priority, &record.Checksum, &record.ChecksumMethod,
			&record.Compressed, &record.StartTime, &record.CompletedTime,
			&record.Duration, &record.ErrorMessage, &record.RetryCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		records = append(records, record)
	}

	return records, nil
}

func (d *Database) GetRecentTransfers(limit int) ([]*TransferRecord, error) {
	query := `
		SELECT id, transfer_id, file_name, file_path, file_size, server_name,
		       protocol, status, mode, priority, checksum, checksum_method,
		       compressed, start_time, completed_time, duration, error_message, retry_count
		FROM transfers
		ORDER BY start_time DESC
		LIMIT ?
	`

	rows, err := d.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query transfers: %w", err)
	}
	defer rows.Close()

	var records []*TransferRecord
	for rows.Next() {
		record := &TransferRecord{}
		err := rows.Scan(
			&record.ID, &record.TransferID, &record.FileName, &record.FilePath,
			&record.FileSize, &record.ServerName, &record.Protocol, &record.Status,
			&record.Mode, &record.Priority, &record.Checksum, &record.ChecksumMethod,
			&record.Compressed, &record.StartTime, &record.CompletedTime,
			&record.Duration, &record.ErrorMessage, &record.RetryCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		records = append(records, record)
	}

	return records, nil
}

func (d *Database) GetStatistics() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	var totalCount, successCount, failedCount int64
	var totalSize int64

	err := d.db.QueryRow("SELECT COUNT(*), COALESCE(SUM(file_size), 0) FROM transfers").Scan(&totalCount, &totalSize)
	if err != nil {
		return nil, err
	}

	err = d.db.QueryRow("SELECT COUNT(*) FROM transfers WHERE status = 'completed'").Scan(&successCount)
	if err != nil {
		return nil, err
	}

	err = d.db.QueryRow("SELECT COUNT(*) FROM transfers WHERE status = 'failed'").Scan(&failedCount)
	if err != nil {
		return nil, err
	}

	stats["total_transfers"] = totalCount
	stats["successful_transfers"] = successCount
	stats["failed_transfers"] = failedCount
	stats["total_size_mb"] = totalSize / 1024 / 1024

	if totalCount > 0 {
		stats["success_rate"] = float64(successCount) / float64(totalCount) * 100
	} else {
		stats["success_rate"] = 0.0
	}

	return stats, nil
}

func (d *Database) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}
