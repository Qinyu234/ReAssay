package world

import (
	"encoding/json"
	"os"
)

func (c *Chain) appendRecordLocked(cmd, call, group string, stage int, kind string, meta RecordMeta, pairs []Pair) (Record, error) {
	record, err := c.prepareRecordLocked(cmd, call, group, stage, kind, meta, pairs)
	if err != nil {
		return Record{}, err
	}
	line, err := json.Marshal(record)
	if err != nil {
		return Record{}, err
	}
	f, err := os.OpenFile(c.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return Record{}, err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return Record{}, err
	}
	if err := f.Sync(); err != nil {
		return Record{}, err
	}
	return record, nil
}
