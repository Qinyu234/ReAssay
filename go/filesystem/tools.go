package filesystem

import (
	"fmt"
	"time"

	"reassay/bash"
	"reassay/world"
)

const (
	readDefaultLimit = 2000
	readMaxLines     = 2000
	readMaxBytes     = 100 * 1024
)

func (m *Manager) Read(path string, offset, limit int) Reply {
	start := time.Now()
	if offset <= 0 {
		offset = 1
	}
	if limit <= 0 {
		limit = readDefaultLimit
	}
	if limit > readMaxLines {
		limit = readMaxLines
	}
	m.barrier()
	m.rw.RLock()
	content, err := m.world.Read(path)
	var digest string
	if err == nil {
		digest = world.DigestOf([]byte(content))
	}
	m.rw.RUnlock()
	if err != nil {
		err = bash.HideHostRootWorld(m.world, fmt.Errorf("read: %s: %w", path, err))
		return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
	}
	output, lines := numberLines(content, offset, limit)
	read := Read{
		Path: path, Digest: digest, Bytes: len(content), Lines: lines,
		Offset: offset, Limit: limit, Via: "read",
	}
	return Reply{Output: output, Reads: []Read{read}, Wall: time.Since(start)}
}
