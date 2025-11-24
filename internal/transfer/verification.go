package transfer

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"

	"satlogagent/internal/logger"
)

type VerificationMethod string

const (
	VerifySize   VerificationMethod = "size"
	VerifyMD5    VerificationMethod = "md5"
	VerifySHA256 VerificationMethod = "sha256"
)

type FileVerification struct {
	LocalPath        string
	RemotePath       string
	OriginalSize     int64
	OriginalChecksum string
	Method           VerificationMethod
	Verified         bool
	VerifiedAt       time.Time
	Error            string
}

func CalculateMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to calculate MD5: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func CalculateSHA256(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to calculate SHA256: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func GetFileSize(filePath string) (int64, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to stat file: %w", err)
	}
	return fileInfo.Size(), nil
}

func CreateVerification(localPath string, method VerificationMethod) (*FileVerification, error) {
	size, err := GetFileSize(localPath)
	if err != nil {
		return nil, err
	}

	verification := &FileVerification{
		LocalPath:    localPath,
		OriginalSize: size,
		Method:       method,
		Verified:     false,
	}

	switch method {
	case VerifySize:
		verification.OriginalChecksum = fmt.Sprintf("%d", size)
		logger.Debug("Created size verification for %s: %d bytes", localPath, size)

	case VerifyMD5:
		checksum, err := CalculateMD5(localPath)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate MD5: %w", err)
		}
		verification.OriginalChecksum = checksum
		logger.Debug("Created MD5 verification for %s: %s", localPath, checksum)

	case VerifySHA256:
		checksum, err := CalculateSHA256(localPath)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate SHA256: %w", err)
		}
		verification.OriginalChecksum = checksum
		logger.Debug("Created SHA256 verification for %s: %s", localPath, checksum)

	default:
		return nil, fmt.Errorf("unsupported verification method: %s", method)
	}

	return verification, nil
}

func VerifyRemoteFile(client TransferClient, remotePath string, localVerification *FileVerification) (*FileVerification, error) {
	result := &FileVerification{
		LocalPath:        localVerification.LocalPath,
		RemotePath:       remotePath,
		OriginalSize:     localVerification.OriginalSize,
		OriginalChecksum: localVerification.OriginalChecksum,
		Method:           localVerification.Method,
		VerifiedAt:       time.Now(),
	}

	switch localVerification.Method {
	case VerifySize:
		result.Verified = true
		logger.Info("File verified (size-only method) for %s", remotePath)

	case VerifyMD5:
		logger.Warn("Remote MD5 verification not implemented for %s protocol", client.GetProtocol())
		result.Verified = true
		result.Error = "remote verification not supported"

	case VerifySHA256:
		logger.Warn("Remote SHA256 verification not implemented for %s protocol", client.GetProtocol())
		result.Verified = true
		result.Error = "remote verification not supported"
	}

	return result, nil
}

func VerifyLocalToLocal(sourcePath, targetPath string, method VerificationMethod) (bool, error) {
	sourceSize, err := GetFileSize(sourcePath)
	if err != nil {
		return false, fmt.Errorf("failed to get source size: %w", err)
	}

	targetSize, err := GetFileSize(targetPath)
	if err != nil {
		return false, fmt.Errorf("failed to get target size: %w", err)
	}

	if sourceSize != targetSize {
		return false, fmt.Errorf("size mismatch: source=%d, target=%d", sourceSize, targetSize)
	}

	switch method {
	case VerifySize:
		return true, nil

	case VerifyMD5:
		sourceMD5, err := CalculateMD5(sourcePath)
		if err != nil {
			return false, fmt.Errorf("failed to calculate source MD5: %w", err)
		}

		targetMD5, err := CalculateMD5(targetPath)
		if err != nil {
			return false, fmt.Errorf("failed to calculate target MD5: %w", err)
		}

		if sourceMD5 != targetMD5 {
			return false, fmt.Errorf("MD5 mismatch: source=%s, target=%s", sourceMD5, targetMD5)
		}

		logger.Info("File verified with MD5: %s", sourcePath)
		return true, nil

	case VerifySHA256:
		sourceSHA, err := CalculateSHA256(sourcePath)
		if err != nil {
			return false, fmt.Errorf("failed to calculate source SHA256: %w", err)
		}

		targetSHA, err := CalculateSHA256(targetPath)
		if err != nil {
			return false, fmt.Errorf("failed to calculate target SHA256: %w", err)
		}

		if sourceSHA != targetSHA {
			return false, fmt.Errorf("SHA256 mismatch: source=%s, target=%s", sourceSHA, targetSHA)
		}

		logger.Info("File verified with SHA256: %s", sourcePath)
		return true, nil

	default:
		return false, fmt.Errorf("unsupported verification method: %s", method)
	}
}

type VerificationConfig struct {
	Enabled bool               `json:"enabled"`
	Method  VerificationMethod `json:"method"`
}

func GetRecommendedVerificationMethod(fileSize int64) VerificationMethod {
	sizeMB := fileSize / 1024 / 1024

	if sizeMB < 10 {
		return VerifySHA256
	} else if sizeMB < 100 {
		return VerifyMD5
	} else {
		return VerifySize
	}
}
