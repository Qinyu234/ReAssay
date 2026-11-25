package world

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func (c *Chain) Records() ([]Record, error) {
	return c.records(false)
}

func (c *Chain) records(strict bool) ([]Record, error) {
	data, err := os.ReadFile(c.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	text := string(data)
	if text == "" {
		return nil, nil
	}
	complete := text
	if !strings.HasSuffix(text, "\n") {
		if strict {
			return nil, fmt.Errorf("chain ends with an incomplete trailing line; refusing to read")
		}
		cut := strings.LastIndexByte(text, '\n')
		complete = text[:cut+1]
	}
	if complete == "" {
		return nil, nil
	}
	lines := strings.Split(strings.TrimSuffix(complete, "\n"), "\n")
	records := make([]Record, 0, len(lines))
	for index, line := range lines {
		var record Record
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			return nil, fmt.Errorf("chain record %d could not be read (records must be JSONL and each must be complete): %w", index+1, err)
		}
		if record.Hash == "" {
			return nil, fmt.Errorf("%w: record %d (seq %d)", ErrLegacyChain, index+1, record.Seq)
		}
		records = append(records, record)
	}
	return records, nil
}
