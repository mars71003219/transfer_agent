// +build windows

package credentials

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	credTargetName = "SatLogAgent"
)

type Credential struct {
	Username string
	Password string
}

var (
	modadvapi32           = windows.NewLazySystemDLL("advapi32.dll")
	procCredWriteW        = modadvapi32.NewProc("CredWriteW")
	procCredReadW         = modadvapi32.NewProc("CredReadW")
	procCredDeleteW       = modadvapi32.NewProc("CredDeleteW")
	procCredFree          = modadvapi32.NewProc("CredFree")
)

type winCred struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

func Save(username, password string) error {
	targetName, err := syscall.UTF16PtrFromString(credTargetName)
	if err != nil {
		return fmt.Errorf("failed to convert target name: %w", err)
	}

	userName, err := syscall.UTF16PtrFromString(username)
	if err != nil {
		return fmt.Errorf("failed to convert username: %w", err)
	}

	passwordBytes := []byte(password)

	cred := winCred{
		Type:               1, // CRED_TYPE_GENERIC
		TargetName:         targetName,
		CredentialBlobSize: uint32(len(passwordBytes)),
		CredentialBlob:     &passwordBytes[0],
		Persist:            2, // CRED_PERSIST_LOCAL_MACHINE
		UserName:           userName,
	}

	ret, _, err := procCredWriteW.Call(
		uintptr(unsafe.Pointer(&cred)),
		0,
	)

	if ret == 0 {
		return fmt.Errorf("CredWriteW failed: %w", err)
	}

	return nil
}

func Load() (*Credential, error) {
	targetName, err := syscall.UTF16PtrFromString(credTargetName)
	if err != nil {
		return nil, fmt.Errorf("failed to convert target name: %w", err)
	}

	var credPtr uintptr

	ret, _, err := procCredReadW.Call(
		uintptr(unsafe.Pointer(targetName)),
		1, // CRED_TYPE_GENERIC
		0,
		uintptr(unsafe.Pointer(&credPtr)),
	)

	if ret == 0 {
		return nil, fmt.Errorf("CredReadW failed: %w", err)
	}

	defer procCredFree.Call(credPtr)

	cred := (*winCred)(unsafe.Pointer(credPtr))

	username := windows.UTF16PtrToString(cred.UserName)

	passwordBytes := make([]byte, cred.CredentialBlobSize)
	for i := uint32(0); i < cred.CredentialBlobSize; i++ {
		passwordBytes[i] = *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(cred.CredentialBlob)) + uintptr(i)))
	}

	return &Credential{
		Username: username,
		Password: string(passwordBytes),
	}, nil
}

func Delete() error {
	targetName, err := syscall.UTF16PtrFromString(credTargetName)
	if err != nil {
		return fmt.Errorf("failed to convert target name: %w", err)
	}

	ret, _, err := procCredDeleteW.Call(
		uintptr(unsafe.Pointer(targetName)),
		1, // CRED_TYPE_GENERIC
		0,
	)

	if ret == 0 {
		return fmt.Errorf("CredDeleteW failed: %w", err)
	}

	return nil
}

func Exists() bool {
	_, err := Load()
	return err == nil
}
