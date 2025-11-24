package transfer

import (
	"fmt"
	"io"
	"os"
	"sync"
)

type ChunkInfo struct {
	Index      int
	Offset     int64
	Size       int64
	TotalSize  int64
	TotalChunks int
}

type ChunkedReader struct {
	file       *os.File
	chunkSize  int64
	totalSize  int64
	currentPos int64
	mu         sync.Mutex
}

func NewChunkedReader(filePath string, chunkSizeMB int) (*ChunkedReader, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	fileInfo, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	chunkSize := int64(chunkSizeMB) * 1024 * 1024

	return &ChunkedReader{
		file:       file,
		chunkSize:  chunkSize,
		totalSize:  fileInfo.Size(),
		currentPos: 0,
	}, nil
}

func (cr *ChunkedReader) GetTotalChunks() int {
	chunks := cr.totalSize / cr.chunkSize
	if cr.totalSize%cr.chunkSize != 0 {
		chunks++
	}
	return int(chunks)
}

func (cr *ChunkedReader) ReadChunk(chunkIndex int) (*ChunkInfo, []byte, error) {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	offset := int64(chunkIndex) * cr.chunkSize

	if offset >= cr.totalSize {
		return nil, nil, io.EOF
	}

	_, err := cr.file.Seek(offset, io.SeekStart)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to seek: %w", err)
	}

	size := cr.chunkSize
	if offset+size > cr.totalSize {
		size = cr.totalSize - offset
	}

	buffer := make([]byte, size)
	n, err := io.ReadFull(cr.file, buffer)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, nil, fmt.Errorf("failed to read chunk: %w", err)
	}

	chunkInfo := &ChunkInfo{
		Index:       chunkIndex,
		Offset:      offset,
		Size:        int64(n),
		TotalSize:   cr.totalSize,
		TotalChunks: cr.GetTotalChunks(),
	}

	return chunkInfo, buffer[:n], nil
}

func (cr *ChunkedReader) Close() error {
	if cr.file != nil {
		return cr.file.Close()
	}
	return nil
}

type ChunkedWriter struct {
	file      *os.File
	totalSize int64
	written   int64
	mu        sync.Mutex
}

func NewChunkedWriter(filePath string, totalSize int64) (*ChunkedWriter, error) {
	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	if err := file.Truncate(totalSize); err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to preallocate file: %w", err)
	}

	return &ChunkedWriter{
		file:      file,
		totalSize: totalSize,
		written:   0,
	}, nil
}

func (cw *ChunkedWriter) WriteChunk(chunkInfo *ChunkInfo, data []byte) error {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	_, err := cw.file.Seek(chunkInfo.Offset, io.SeekStart)
	if err != nil {
		return fmt.Errorf("failed to seek: %w", err)
	}

	n, err := cw.file.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write chunk: %w", err)
	}

	cw.written += int64(n)

	return nil
}

func (cw *ChunkedWriter) GetProgress() float64 {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	if cw.totalSize == 0 {
		return 0
	}

	return float64(cw.written) / float64(cw.totalSize) * 100
}

func (cw *ChunkedWriter) Close() error {
	if cw.file != nil {
		return cw.file.Close()
	}
	return nil
}

type RateLimiter struct {
	maxBytesPerSec int64
	lastCheck      int64
	bytesRead      int64
	mu             sync.Mutex
}

func NewRateLimiter(maxMBps int) *RateLimiter {
	return &RateLimiter{
		maxBytesPerSec: int64(maxMBps) * 1024 * 1024,
	}
}

func (rl *RateLimiter) Wait(bytes int64) {
	if rl.maxBytesPerSec <= 0 {
		return
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.bytesRead += bytes
}
