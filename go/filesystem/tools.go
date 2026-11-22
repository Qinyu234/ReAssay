package filesystem

import (
	"fmt"
	"strings"
	"time"

	"reassay/bash"
	"reassay/world"
)

const (
	readDefaultLimit = 2000
	readMaxLines     = 2000
	readMaxBytes     = 100 * 1024
)

func writeOp(path string, prior, next []byte) world.Op {
	if prior != nil {
		if splice, ok := world.SpliceOp(path, prior, next); ok {
			return splice
		}
	}
	return world.Op{Kind: world.KindRedirect, Path: path, Content: next}
}

func (m *Manager) Write(path, content, call string) Reply {
	start := time.Now()
	bytes := []byte(content)

	ticket := m.submitWrite()
	m.waitWrite(ticket)

	m.rw.Lock()
	group := world.NewGroup()
	err := m.chain.Begin("write " + path)
	began := err == nil
	var record world.Record
	changed := false
	if err == nil {
		prior, readErr := m.world.ReadBytes(path)
		if readErr != nil {
			prior = nil
		}
		op := writeOp(path, prior, bytes)
		var pair world.Pair
		pair, err = applyOp(m.world, op)
		changed = err == nil
		if err == nil {
			record, err = m.appendRecord("write "+path, call, group, 1, []world.Pair{pair})
		}
	}
	if began && (err == nil || !changed) {
		m.chain.End()
	}
	m.rw.Unlock()
	m.finishWrite()

	if err != nil {
		err = bash.HideHostRootWorld(m.world, fmt.Errorf("write: %s: %w", path, err))
		return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
	}
	return Reply{
		Group:   group,
		Output:  fmt.Sprintf("wrote %d bytes to %s", len(bytes), path),
		Atoms:   []Atom{{Stage: 1, Cmd: record.Cmd, Seq: record.Seq, Changed: record.Paths(), Exit: 0}},
		Seq:     record.Seq,
		Changed: record.Paths(),
		Wall:    time.Since(start),
	}
}

func (m *Manager) Edit(path, old, new, call string) Reply {
	start := time.Now()
	if old == "" {
		return Reply{Err: fmt.Errorf("edit: old is empty"), Exit: 1, Wall: time.Since(start)}
	}

	ticket := m.submitWrite()
	m.waitWrite(ticket)

	m.rw.Lock()
	current, err := m.world.Read(path)
	if err == nil {
		count := strings.Count(current, old)
		switch {
		case count == 0:
			err = fmt.Errorf("edit: old text not found in %s", path)
		case count > 1:
			err = fmt.Errorf("edit: old text occurs %d times in %s; make it unique", count, path)
		}
	}
	group := world.NewGroup()
	var record world.Record
	changed := false
	began := false
	if err == nil {
		err = m.chain.Begin("edit " + path)
		began = err == nil
	}
	if err == nil {
		next := []byte(strings.Replace(current, old, new, 1))
		op := writeOp(path, []byte(current), next)
		var pair world.Pair
		pair, err = applyOp(m.world, op)
		changed = err == nil
		if err == nil {
			record, err = m.appendRecord("edit "+path, call, group, 1, []world.Pair{pair})
		}
	}
	if began && (err == nil || !changed) {
		m.chain.End()
	}
	m.rw.Unlock()
	m.finishWrite()

	if err != nil {
		if strings.HasPrefix(err.Error(), "edit: ") {
			return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
		}
		err = bash.HideHostRootWorld(m.world, fmt.Errorf("edit: %s: %w", path, err))
		return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
	}
	return Reply{
		Group:   group,
		Output:  fmt.Sprintf("edited %s", path),
		Atoms:   []Atom{{Stage: 1, Cmd: record.Cmd, Seq: record.Seq, Changed: record.Paths(), Exit: 0}},
		Seq:     record.Seq,
		Changed: record.Paths(),
		Wall:    time.Since(start),
	}
}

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

func numberLines(content string, offset, limit int) (string, int) {
	lines := splitLines(content)
	start := offset - 1
	if start > len(lines) {
		start = len(lines)
	}
	end := start + limit
	if end > len(lines) {
		end = len(lines)
	}

	var b strings.Builder
	given := 0
	for index := start; index < end; index++ {
		line := fmt.Sprintf("%d\t%s\n", index+1, lines[index])
		if b.Len()+len(line)+100 > readMaxBytes {
			break
		}
		b.WriteString(line)
		given++
	}
	if start+given < len(lines) {
		fmt.Fprintf(&b, "…（共 %d 行，从第 %d 行起只给了 %d 行）\n", len(lines), offset, given)
	}
	return b.String(), given
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\r")
	}
	return lines
}

func applyOp(w *world.World, op world.Op) (world.Pair, error) {
	inverse, err := op.Inverse(w)
	if err != nil {
		return world.Pair{}, err
	}
	if err := op.Apply(w); err != nil {
		return world.Pair{}, err
	}
	return world.Pair{Forward: op, Inverse: inverse}, nil
}
