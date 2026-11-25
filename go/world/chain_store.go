package world

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

func OpenChain(stateRoot string) (*Chain, error) {
	if err := os.MkdirAll(stateRoot, 0o755); err != nil {
		return nil, err
	}
	return &Chain{path: filepath.Join(stateRoot, "chain.jsonl")}, nil
}

func (c *Chain) Path() string { return c.path }

func (c *Chain) WithWriteLock(fn func() error) error {
	absolute, err := filepath.Abs(c.path)
	if err != nil {
		return err
	}
	key := lockKey(absolute)
	value, _ := chainLocks.LoadOrStore(key, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	defer mutex.Unlock()

	lock := newFileLock(filepath.Join(filepath.Dir(absolute), "lock"))
	if err := lock.acquire(writeLockTimeout); err != nil {
		return fmt.Errorf("waiting for write lock: %w", err)
	}
	defer lock.release()
	return fn()
}
