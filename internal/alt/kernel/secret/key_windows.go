package secret

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

type protectedData struct {
	Size uint32
	Data *byte
}

var (
	cryptProtectData   = syscall.NewLazyDLL("crypt32.dll").NewProc("CryptProtectData")
	cryptUnprotectData = syscall.NewLazyDLL("crypt32.dll").NewProc("CryptUnprotectData")
	localFree          = syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree")
)

func loadKeyWindows(path string) ([]byte, error) {
	if name := strings.TrimSpace(os.Getenv("REASSAY_VAULT_KEY")); name != "" {
		key, err := hex.DecodeString(name)
		if err != nil || len(key) != 32 {
			return nil, errors.New("invalid vault key")
		}
		return key, nil
	}
	sealed, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		sealed, err = sealKey(key)
		if err != nil {
			return nil, err
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(sealed); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err := file.Sync(); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err := file.Close(); err != nil {
			return nil, err
		}
		if err := secureKeyFile(path); err != nil {
			return nil, err
		}
		return key, nil
	}
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("invalid vault key file")
	}
	return unsealKey(sealed)
}

func secureKeyFile(path string) error {
	return secureWithOwner(path)
}

func sealKey(key []byte) ([]byte, error) {
	if len(key) == 0 {
		return nil, errors.New("invalid key")
	}
	input := protectedData{Size: uint32(len(key)), Data: &key[0]}
	var output protectedData
	result, _, _ := cryptProtectData.Call(uintptr(unsafe.Pointer(&input)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&output)))
	if result == 0 {
		return nil, errors.New("DPAPI protection failed")
	}
	defer localFree.Call(uintptr(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, output.Size)...), nil
}

func unsealKey(sealed []byte) ([]byte, error) {
	if len(sealed) == 0 {
		return nil, errors.New("invalid sealed key")
	}
	input := protectedData{Size: uint32(len(sealed)), Data: &sealed[0]}
	var output protectedData
	result, _, _ := cryptUnprotectData.Call(uintptr(unsafe.Pointer(&input)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&output)))
	if result == 0 {
		return nil, errors.New("DPAPI unprotection failed")
	}
	defer localFree.Call(uintptr(unsafe.Pointer(output.Data)))
	key := append([]byte(nil), unsafe.Slice(output.Data, output.Size)...)
	if len(key) != 32 {
		for index := range key {
			key[index] = 0
		}
		return nil, errors.New("invalid sealed key")
	}
	return key, nil
}
