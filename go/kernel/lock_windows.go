//go:build windows

// Windows 的跨进程写锁：靠 CreateFile 的共享模式做互斥。
//
// 这里不用 LockFileEx，也不用自己写租约文件：以「不共享」模式打开
// `.reassay/lock`，第二个打开者会立刻拿到 ERROR_SHARING_VIOLATION（32），
// 而不是阻塞。进程死掉时系统回收句柄，锁自动消失——租约文件做不到这一点
// （崩溃会留下一个永远删不掉的锁）。
//
// 拿不到就短睡重试，直到超时。2ms 的间隔在交互场景里够用，也不至于把一个
// 核跑满。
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
			0, // 不共享：这就是锁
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
