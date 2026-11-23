//go:build windows

package world

import (
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	genericRead      = 0x80000000
	genericWrite     = 0x40000000
	fileShareRead    = 0x00000001
	openAlways       = 4
	fileAttrNormal   = 0x80
	sharingViolation = syscall.Errno(32)
)

type fileLock struct {
	path string
	h    syscall.Handle
	held bool
}

func newFileLock(path string) *fileLock { return &fileLock{path: path} }

func lockKey(path string) string {
	return strings.ToLower(filepath.Clean(path))
}

func (l *fileLock) acquire(timeout time.Duration) error {
	name, err := syscall.UTF16PtrFromString(l.path)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(timeout)
	for {
		h, err := syscall.CreateFile(name, genericRead|genericWrite,
			fileShareRead,
			nil, openAlways, fileAttrNormal, 0)
		if err == nil {
			l.h, l.held = h, true
			return nil
		}
		if err != sharingViolation {
			return fmt.Errorf("开锁文件 %s：%w", l.path, err)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("等锁 %s 超时（%s）：有别的进程正在写", l.path, timeout)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (l *fileLock) release() {
	if !l.held {
		return
	}
	syscall.CloseHandle(l.h)
	l.held = false
}
