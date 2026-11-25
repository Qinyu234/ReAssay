package modelserver

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

type ledger struct {
	path string
	mu   sync.Mutex
}

func (l *ledger) append(line UsageLine) error {
	raw, err := json.Marshal(line)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("modelserver: open usage ledger: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(append(raw, '\n')); err != nil {
		return fmt.Errorf("modelserver: write usage ledger: %w", err)
	}
	return nil
}

func (l *ledger) count() (int, error) {
	raw, err := os.ReadFile(l.path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("modelserver: read usage ledger: %w", err)
	}
	count := 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count, nil
}

func (l *ledger) tail(limit int) ([]UsageLine, error) {
	raw, err := os.ReadFile(l.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("modelserver: read usage ledger: %w", err)
	}
	lines, err := decodeLedger(string(raw))
	if err != nil {
		return nil, err
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return lines, nil
}

func decodeLedger(raw string) ([]UsageLine, error) {
	var lines []UsageLine
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var entry UsageLine
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, fmt.Errorf("modelserver: decode usage ledger: %w", err)
		}
		lines = append(lines, entry)
	}
	return lines, nil
}
