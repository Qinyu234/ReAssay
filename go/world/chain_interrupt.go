package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Interrupt struct {
	At  time.Time `json:"at"`
	Cmd string    `json:"cmd"`
}

func (c *Chain) pendingPath() string {
	return filepath.Join(filepath.Dir(c.path), "pending.json")
}

func (c *Chain) Begin(cmd string) error {
	line, err := json.Marshal(Interrupt{At: time.Now(), Cmd: cmd})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(c.pendingPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

func (c *Chain) End() error {
	if err := os.Remove(c.pendingPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (c *Chain) Interrupted() (Interrupt, bool, error) {
	line, err := os.ReadFile(c.pendingPath())
	if os.IsNotExist(err) {
		return Interrupt{}, false, nil
	}
	if err != nil {
		return Interrupt{}, false, err
	}
	var interrupt Interrupt
	if err := json.Unmarshal(line, &interrupt); err != nil {
		return Interrupt{}, false, fmt.Errorf("pending.json: %w", err)
	}
	return interrupt, true, nil
}
