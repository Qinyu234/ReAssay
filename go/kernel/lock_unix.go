//go:build !windows

package kernel

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

type unixLock struct {
	path string
	file *os.File
}

func newLocker(path string) locker { return &unixLock{path: path} }

func (l *unixLock) acquire(timeout time.Duration) error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return fmt.Errorf("开锁文件 %s：%w", l.path, err)
	}
	deadline := time.Now().Add(timeout)
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			l.file = f
			return nil
		}
		if time.Now().After(deadline) {
			f.Close()
			return fmt.Errorf("等锁 %s 超时（%s）：有别的进程正在写", l.path, timeout)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func (l *unixLock) release() {
	if l.file == nil {
		return
	}
	syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN)
	l.file.Close()
	l.file = nil
}
