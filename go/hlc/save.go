package hlc

import (
	"encoding/json"
	"errors"
	"fmt"
)

func (c *Clock) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.path == "" {
		return errors.New("hlc: no persistence path configured")
	}
	data, err := json.Marshal(diskState{
		Wall:    c.wall,
		Counter: c.counter,
		Node:    c.node,
	})
	if err != nil {
		return fmt.Errorf("hlc: encode state: %w", err)
	}
	data = append(data, '\n')
	if err := writeFileAtomic(c.path, data); err != nil {
		return fmt.Errorf("hlc: save state %s: %w", c.path, err)
	}
	return nil
}
