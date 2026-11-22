//go:build windows

package kernel

import (
	"fmt"
	"syscall"
	"time"
)

const (
	genericRead      = 0x80000000
	genericWrite     = 0x40000000
	openAlways       = 4
	fileAttrNormal   = 0x80
	sharingViolation = syscall.Errno(32)
)

type winLock struct {
	path string
	h    syscall.Handle
	held bool
}

func newLocker(path string) locker { return &winLock{path: path} }

func (l *winLock) acquire(timeout time.Duration) error {
	name, err := syscall.UTF16PtrFromString(l.path)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(timeout)
	for {
		h, err := syscall.CreateFile(name, genericRead|genericWrite,
			0,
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

func (l *winLock) release() {
	if !l.held {
		return
	}
	syscall.CloseHandle(l.h)
	l.held = false
}
