package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	baselineName = "baseline.json"
	baselineTmp  = "baseline.json.tmp"
)

type baselineDisk struct {
	Time  int64             `json:"time"`
	Files map[string]string `json:"files"`
}

func (w *World) LoadBaseline() (*Snapshot, int64, bool, error) {
	bytes, err := os.ReadFile(filepath.Join(w.State(), baselineName))
	if os.IsNotExist(err) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}
	var disk baselineDisk
	if err := json.Unmarshal(bytes, &disk); err != nil {
		return nil, 0, false, fmt.Errorf("failed to parse baseline.json: %w", err)
	}
	return &Snapshot{Files: disk.Files}, disk.Time, true, nil
}

func (w *World) SaveBaseline(snap *Snapshot) (int64, error) {
	if err := os.MkdirAll(w.State(), 0o755); err != nil {
		return 0, err
	}
	at := time.Now().UnixMilli()
	bytes, err := json.Marshal(baselineDisk{Time: at, Files: snap.Files})
	if err != nil {
		return 0, err
	}
	tmp := filepath.Join(w.State(), baselineTmp)
	if err := os.WriteFile(tmp, bytes, 0o644); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, filepath.Join(w.State(), baselineName)); err != nil {
		return 0, err
	}
	return at, nil
}
