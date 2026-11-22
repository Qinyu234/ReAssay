package filesystem

// bash 之外的基础工具：整文件写、唯一替换、带行号读。
//
// 写走和 bash 完全相同的路径：票号 → 写锁 → 逆元先算 → 应用 → 入链。
// 读只走读路径：不产生链记录，也不占写锁。

import (
	"fmt"
	"strings"
	"time"

	"reassay/bash"
	"reassay/world"
)

const (
	// readDefaultLimit 是默认返回的行数。
	readDefaultLimit = 2000
	// readMaxLines 是单次能返回的最大行数。
	readMaxLines = 2000
	// readMaxBytes 是单次能返回的最大字节数。
	readMaxBytes = 100 * 1024
)

// writeOp 选一条最小的写指令。
//
// 文件已经存在时用 fs.splice：链上只留差异窗口，「谁改了这一行」才查得出来，
// 撤销也按 pre/post 内容锚定回滚。借不到邻居字节（文件被改空）或者本来就是
// 新文件，才退回整文件 fs.redirect。
func writeOp(path string, prior, next []byte) world.Op {
	if prior != nil {
		if splice, ok := world.SpliceOp(path, prior, next); ok {
			return splice
		}
	}
	return world.Op{Kind: world.KindRedirect, Path: path, Content: next}
}

// Write 整文件写入：覆盖或新建，内容原样落盘，父目录按需建。
// call 是模型这次工具调用的 id，原样写进链记录。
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
	// 只有真的 Begin 过才 End：Begin 失败时 End 会把上一次崩溃留下的 pending
	// 标记一并抹掉，那一笔就再也没人记得了。
	if began && (err == nil || !changed) {
		m.chain.End()
	}
	m.rw.Unlock()
	m.finishWrite()

	if err != nil {
		// 世界错误来自 os，带宿主绝对路径；在交给模型之前换成虚拟坐标。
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

// Edit 把文件里唯一一处 old 换成 new。old 不唯一就一个字节都不写。
// call 是模型这次工具调用的 id，原样写进链记录。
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
		// 独占替换的三种拒绝已经有完整措辞，不再套一层路径。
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

// Read 读文本文件，返回带行号的正文。只读：不产生链记录，也不占写锁；
// 读的凭据随 Reply.Reads 交给会话。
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

	// 先过读屏障：看得见提交在它之前的全部写。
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

// numberLines 给正文加行号，返回实际给出的行数（受行数与字节上限约束）。
// 超过时在末尾说明截掉了多少。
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
		// 单次最多 100KB：给末尾那行说明留出位置。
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

// splitLines 按行切开，去掉末尾换行带来的空行；CRLF 的 \r 不进正文。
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

// applyOp 先算逆元再应用。逆元算不出来就不写。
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
