package transfer

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func CompressFile(sourcePath string, level int) (string, error) {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return "", fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	compressedPath := sourcePath + ".gz"
	compressedFile, err := os.Create(compressedPath)
	if err != nil {
		return "", fmt.Errorf("failed to create compressed file: %w", err)
	}
	defer compressedFile.Close()

	gzipWriter, err := gzip.NewWriterLevel(compressedFile, level)
	if err != nil {
		return "", fmt.Errorf("failed to create gzip writer: %w", err)
	}
	defer gzipWriter.Close()

	gzipWriter.Name = filepath.Base(sourcePath)

	_, err = io.Copy(gzipWriter, sourceFile)
	if err != nil {
		os.Remove(compressedPath)
		return "", fmt.Errorf("failed to compress file: %w", err)
	}

	return compressedPath, nil
}

func DecompressFile(compressedPath string, targetPath string) error {
	compressedFile, err := os.Open(compressedPath)
	if err != nil {
		return fmt.Errorf("failed to open compressed file: %w", err)
	}
	defer compressedFile.Close()

	gzipReader, err := gzip.NewReader(compressedFile)
	if err != nil {
		return fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer gzipReader.Close()

	targetFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("failed to create target file: %w", err)
	}
	defer targetFile.Close()

	_, err = io.Copy(targetFile, gzipReader)
	if err != nil {
		return fmt.Errorf("failed to decompress file: %w", err)
	}

	return nil
}

func GetCompressionRatio(originalPath, compressedPath string) (float64, error) {
	originalInfo, err := os.Stat(originalPath)
	if err != nil {
		return 0, err
	}

	compressedInfo, err := os.Stat(compressedPath)
	if err != nil {
		return 0, err
	}

	originalSize := float64(originalInfo.Size())
	compressedSize := float64(compressedInfo.Size())

	if originalSize == 0 {
		return 0, nil
	}

	ratio := (1 - (compressedSize / originalSize)) * 100
	return ratio, nil
}
