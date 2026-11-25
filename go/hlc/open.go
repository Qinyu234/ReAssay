package hlc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

func New(node, path string) (*Clock, error) {
	return NewWithOptions(node, path, Options{})
}

func NewWithOptions(node, path string, opts Options) (*Clock, error) {
	if node == "" {
		return nil, errors.New("hlc: node must not be empty")
	}
	maxRemoteAhead := int64(DefaultMaxRemoteAhead / time.Millisecond)
	switch {
	case opts.MaxRemoteAhead > 0:
		maxRemoteAhead = opts.MaxRemoteAhead.Milliseconds()
	case opts.MaxRemoteAhead < 0:
		maxRemoteAhead = -1
	}
	c := &Clock{node: node, path: path, now: time.Now, maxRemoteAhead: maxRemoteAhead}
	if path == "" {
		return c, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c, nil
		}
		return nil, fmt.Errorf("hlc: read state %s: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return c, nil
	}

	var st diskState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("hlc: parse state %s: %w", path, err)
	}
	c.wall = st.Wall
	c.counter = st.Counter
	c.started = st.Wall != 0 || st.Counter != 0
	return c, nil
}
