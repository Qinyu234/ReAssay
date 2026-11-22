package filesystem

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"reassay/bash"
	"reassay/hlc"
	"reassay/world"
)

const maxAtoms = 64

type Atom struct {
	Stage   int      `json:"stage"`
	Cmd     string   `json:"cmd"`
	Seq     int64    `json:"seq,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Exit    int      `json:"exit"`
	Skipped bool     `json:"skipped,omitempty"`
	Err     string   `json:"err,omitempty"`
}

type Reply struct {
	Group   string
	Output  string
	Exit    int
	Err     error
	Atoms   []Atom
	Cwd     string
	Seq     int64
	Changed []string
	Reads   []Read
	Wall    time.Duration
}

type Manager struct {
	world *world.World
	chain *world.Chain
	mount bash.Mount

	rw sync.RWMutex

	Clock *hlc.Clock

	mu        sync.Mutex
	cond      *sync.Cond
	next      uint64
	serving   uint64
	submitted uint64
	applied   uint64
}

func New(w *world.World, chain *world.Chain, mount bash.Mount) (*Manager, error) {
	if w == nil || chain == nil {
		return nil, errors.New("filesystem: 世界和链都必须给出")
	}
	if !mount.Valid() {
		return nil, fmt.Errorf(
			"filesystem: 挂载点不合法（owner=%q project=%q）：两个名字都必须非空，且是合法路径段（只允许字母数字、-、_；不能是 . 或 ..）",
			mount.Owner, mount.Project)
	}
	if err := chain.Verify(); err != nil {
		return nil, fmt.Errorf("filesystem: 指令链校验失败，拒绝记账：%w", err)
	}
	manager := &Manager{world: w, chain: chain, mount: mount}
	manager.cond = sync.NewCond(&manager.mu)
	return manager, nil
}

func (m *Manager) Run(ctx context.Context, script, call string) Reply {
	start := time.Now()
	reply := Reply{}
	fail := func(err error, code int) Reply {
		reply.Err = bash.HideHostRootWorld(m.world, err)
		reply.Exit = code
		reply.Wall = time.Since(start)
		return reply
	}

	parsed, err := bash.ParseScript(script)
	if err != nil {
		return fail(err, 1)
	}
	if len(parsed.Atoms) == 0 {
		reply.Wall = time.Since(start)
		return reply
	}
	if len(parsed.Atoms) > maxAtoms {
		return fail(fmt.Errorf("这段脚本拆出 %d 段，超过上限 %d；拆成几次调用", len(parsed.Atoms), maxAtoms), 1)
	}

	m.barrier()
	reply.Group = world.NewGroup()

	cwd := m.mount.Start()
	var out strings.Builder
	ok := true
	for index, atom := range parsed.Atoms {
		if err := ctx.Err(); err != nil {
			return fail(err, 1)
		}
		info := Atom{Stage: index + 1, Cmd: atom.Text}
		if shouldSkip(atom.Op, ok) {
			info.Skipped = true
			reply.Atoms = append(reply.Atoms, info)
			continue
		}

		result := m.runAtom(ctx, atom, call, reply.Group, info.Stage, cwd)
		cwd = result.cwd
		out.WriteString(result.text)
		result.err = bash.HideHostRootWorld(m.world, result.err)
		info.Exit, info.Seq, info.Changed = result.exit, result.seq, result.changed
		if result.err != nil {
			info.Err = result.err.Error()
		}
		reply.Atoms = append(reply.Atoms, info)
		reply.Seq = info.Seq
		reply.Changed = append(reply.Changed, info.Changed...)
		reply.Reads = append(reply.Reads, result.reads...)
		reply.Exit = result.exit
		reply.Err = result.err
		if result.err != nil && result.exit == 0 {
			reply.Exit = 1
		}
		ok = result.err == nil && result.exit == 0
	}

	reply.Output = out.String()
	reply.Cwd = cwd
	reply.Wall = time.Since(start)
	return reply
}

type atomResult struct {
	text    string
	exit    int
	seq     int64
	changed []string
	reads   []Read
	cwd     string
	err     error
}

func (m *Manager) runAtom(ctx context.Context, atom bash.Atom, call, group string, stage int, cwd string) atomResult {
	if !atom.Write() {
		m.rw.RLock()
		text, exit, pairs, next, err := bash.Run(ctx, m.world, atom, cwd, m.mount)
		var reads []Read
		if err == nil {
			reads = m.readRecords(atom, cwd, call)
		}
		m.rw.RUnlock()
		return atomResult{text: text, exit: exit, err: err, changed: changedPaths(pairs), reads: reads, cwd: next}
	}

	ticket := m.submitWrite()
	m.waitWrite(ticket)

	m.rw.Lock()
	if beginErr := m.chain.Begin(atom.Text); beginErr != nil {
		m.rw.Unlock()
		m.finishWrite()
		return atomResult{err: beginErr, cwd: cwd}
	}
	text, exit, pairs, next, err := bash.Run(ctx, m.world, atom, cwd, m.mount)
	var seq int64
	var changed []string
	if err == nil && len(pairs) > 0 {
		record, appendErr := m.appendRecord(atom.Text, call, group, stage, pairs)
		if appendErr != nil {
			err = appendErr
		} else {
			seq, changed = record.Seq, record.Paths()
		}
	}
	if err == nil || (len(pairs) == 0 && !errors.Is(err, bash.ErrWorldMayBeDirty)) {
		m.chain.End()
	}
	m.rw.Unlock()
	m.finishWrite()
	return atomResult{text: text, exit: exit, seq: seq, changed: changed, cwd: next, err: err}
}

func (m *Manager) appendRecord(cmd, call, group string, stage int, pairs []world.Pair) (world.Record, error) {
	if m.Clock == nil {
		return m.chain.AppendAtom(cmd, call, group, stage, pairs)
	}
	stamp := m.Clock.Now()
	record, err := m.chain.AppendAtomMeta(cmd, call, group, stage, pairs, world.RecordMeta{
		Actor: "model",
		Stamp: stamp.String(),
	})
	if err != nil {
		return world.Record{}, err
	}
	if err := m.Clock.Save(); err != nil {
		return world.Record{}, fmt.Errorf("记录已入链，但时钟存不下来：%w", err)
	}
	return record, nil
}

func (m *Manager) submitWrite() uint64 {
	m.mu.Lock()
	ticket := m.next
	m.next++
	m.submitted++
	m.mu.Unlock()
	return ticket
}

func (m *Manager) waitWrite(ticket uint64) {
	m.mu.Lock()
	for m.serving != ticket {
		m.cond.Wait()
	}
	m.mu.Unlock()
}

func (m *Manager) finishWrite() {
	m.mu.Lock()
	m.serving++
	m.applied++
	m.cond.Broadcast()
	m.mu.Unlock()
}

func (m *Manager) barrier() {
	m.mu.Lock()
	want := m.submitted
	for m.applied < want {
		m.cond.Wait()
	}
	m.mu.Unlock()
}

func shouldSkip(op bash.Op, ok bool) bool {
	switch op {
	case bash.OpAnd:
		return !ok
	case bash.OpOr:
		return ok
	}
	return false
}

func changedPaths(pairs []world.Pair) []string {
	if len(pairs) == 0 {
		return nil
	}
	return world.Record{Pairs: pairs}.Paths()
}
