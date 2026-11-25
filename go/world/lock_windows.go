package world

import (
	"fmt"
	"syscall"
	"time"
)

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
			return fmt.Errorf("open lock file %s: %w", l.path, err)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for lock %s (%s): another process is writing", l.path, timeout)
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
