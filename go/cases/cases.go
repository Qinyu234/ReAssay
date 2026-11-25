package cases

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

func Load(dir string) (Plan, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "case.json"))
	if err != nil {
		return Plan{}, fmt.Errorf("%s: read case.json: %w", dir, err)
	}
	var plan Plan
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&plan); err != nil {
		return Plan{}, fmt.Errorf("%s: decode case.json: %w", dir, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errors.New("multiple JSON values")
		}
		return Plan{}, fmt.Errorf("%s: decode case.json: %w", dir, err)
	}
	if err := plan.Validate(); err != nil {
		return Plan{}, fmt.Errorf("%s: %w", dir, err)
	}
	if filepath.Base(dir) != plan.ID {
		return Plan{}, fmt.Errorf("%s: directory name does not match id %q", dir, plan.ID)
	}
	return plan, nil
}

func Discover(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read case root: %w", err)
	}
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if _, err := os.Stat(filepath.Join(dir, "case.json")); err == nil {
			dirs = append(dirs, dir)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s: inspect case.json: %w", dir, err)
		}
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("no cases found under %s", root)
	}
	sort.Strings(dirs)
	return dirs, nil
}
