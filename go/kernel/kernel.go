package kernel

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"reassay/hlc"
	"reassay/world"
)

type Actor string

const (
	ActorHuman    Actor = "human"
	ActorModel    Actor = "model"
	ActorExternal Actor = "external"
)

var ErrConflict = errors.New("版本冲突")

var ErrTargetExists = errors.New("目标已存在")

var ErrNoParent = errors.New("目标目录不存在")

var ErrNoActor = errors.New("没有 actor：写入口不接受匿名改动")

type Meta struct {
	Actor   Actor
	Owner   string
	Call    string
	Group   string
	Cmd     string
	TraceID string
	SpanID  string
}

type Receipt struct {
	Seq     int64
	Hash    string
	Stamp   string
	Changed []string
	TraceID string
	SpanID  string
}

type K struct {
	world *world.World
	chain *world.Chain
	clock *hlc.Clock
}

func Open(root string) (*K, error) {
	w, err := world.Open(root)
	if err != nil {
		return nil, fmt.Errorf("kernel: 打不开世界：%w", err)
	}
	state := w.State()
	chain, err := world.OpenChain(state)
	if err != nil {
		return nil, fmt.Errorf("kernel: 打不开链：%w", err)
	}
	if err := chain.Verify(); err != nil {
		return nil, fmt.Errorf("kernel: 链校验失败，拒绝记账：%w", err)
	}
	clock, err := hlc.Open(state)
	if err != nil {
		return nil, fmt.Errorf("kernel: 时钟：%w", err)
	}

	return &K{
		world: w,
		chain: chain,
		clock: clock,
	}, nil
}

func (k *K) World() *world.World { return k.world }

func (k *K) Chain() *world.Chain { return k.chain }

func (k *K) Interrupted() (world.Interrupt, bool, error) { return k.chain.Interrupted() }

func (k *K) Apply(m Meta, ops []world.Op) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	if len(ops) == 0 {
		return Receipt{}, nil
	}
	var out Receipt
	err := k.withLock(func() error {
		var err error
		out, err = k.applyLocked(m, ops)
		return err
	})
	return out, err
}

func (k *K) WriteFile(m Meta, path string, text []byte, base string) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	var out Receipt
	err := k.withLock(func() error {
		prior, exists, err := k.readMaybe(path)
		if err != nil {
			return err
		}
		if err := checkBase(path, prior, exists, base); err != nil {
			return err
		}
		if exists && bytes.Equal(prior, text) {
			return nil
		}
		op := world.Op{Kind: world.KindRedirect, Path: path, Content: text}
		if exists {
			if splice, ok := world.SpliceOp(path, prior, text); ok {
				op = splice
			}
		}
		if m.Cmd == "" {
			m.Cmd = "save " + path
		}
		var err2 error
		out, err2 = k.applyLocked(m, []world.Op{op})
		return err2
	})
	return out, err
}

func (k *K) RenameFile(m Meta, from, to string) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	var out Receipt
	err := k.withLock(func() error {
		exists, err := k.world.ExistsFile(from)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w：%s", fs.ErrNotExist, from)
		}
		parent := parentOf(to)
		if parent != "" {
			dir, err := k.world.IsDir(parent)
			if err != nil {
				return fmt.Errorf("%w：%s", ErrNoParent, parent)
			}
			if !dir {
				return fmt.Errorf("%w：%s", ErrNoParent, parent)
			}
		}
		if m.Cmd == "" {
			m.Cmd = "rename " + from + " -> " + to
		}
		var err2 error
		out, err2 = k.applyLocked(m, []world.Op{{
			Kind: world.KindMv, Src: from, Dst: to,
		}})
		if errors.Is(err2, world.ErrRenameTargetExists) {
			return fmt.Errorf("%w：%s", ErrTargetExists, to)
		}
		return err2
	})
	return out, err
}

func (k *K) DeleteFile(m Meta, path string) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	var out Receipt
	err := k.withLock(func() error {
		exists, err := k.world.ExistsFile(path)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w：%s", fs.ErrNotExist, path)
		}
		if m.Cmd == "" {
			m.Cmd = "delete " + path
		}
		var err2 error
		out, err2 = k.applyLocked(m, []world.Op{{Kind: world.KindRm, Path: path}})
		return err2
	})
	return out, err
}

func parentOf(path string) string {
	at := strings.LastIndex(path, "/")
	if at <= 0 {
		return ""
	}
	return path[:at]
}

type SyncReceipt struct {
	Created bool
	Time    int64
	Changed int
	Added   int
	Removed int
	Pairs   int
	Seq     int64
	Hash    string
	Stamp   string
}

func (k *K) Reconcile(m Meta) (SyncReceipt, error) {
	if m.Actor == "" {
		return SyncReceipt{}, ErrNoActor
	}
	var out SyncReceipt
	err := k.withLock(func() error {
		var err error
		out, err = k.reconcileLocked(m)
		return err
	})
	return out, err
}

func (k *K) reconcileLocked(m Meta) (SyncReceipt, error) {
	before, _, hasBaseline, err := k.world.LoadBaseline()
	if err != nil {
		return SyncReceipt{}, fmt.Errorf("读基准：%w", err)
	}
	if !hasBaseline {
		after, err := k.world.Capture()
		if err != nil {
			return SyncReceipt{}, err
		}
		at, err := k.world.SaveBaseline(after)
		if err != nil {
			return SyncReceipt{}, err
		}
		return SyncReceipt{Created: true, Time: at}, nil
	}

	after, err := k.world.Capture()
	if err != nil {
		return SyncReceipt{}, err
	}
	diff := world.Compare(before, after)
	out := SyncReceipt{
		Changed: len(diff.Changed),
		Added:   len(diff.Added),
		Removed: len(diff.Removed),
	}

	marker := m.Cmd
	if marker == "" {
		marker = "对账（人工/IDE）"
	}
	if err := k.chain.Begin(marker); err != nil {
		return out, fmt.Errorf("留不下记号，不动世界：%w", err)
	}

	group := m.Group
	if group == "" {
		group = world.NewGroup()
	}
	pairs, err := k.world.MergeExternal(before, after)
	if err != nil {
		return out, err
	}
	out.Pairs = len(pairs)
	if len(pairs) == 0 {
		at, err := k.world.SaveBaseline(after)
		if err != nil {
			return out, err
		}
		out.Time = at
		return out, k.chain.End()
	}

	cmd := m.Cmd
	if cmd == "" {
		cmd = fmt.Sprintf("对账：%d 个路径（人工/IDE）", len(pairs))
	}
	if err := k.chain.Begin(cmd); err != nil {
		return out, err
	}
	stamp := k.clock.Now()
	record, err := k.chain.AppendAtomMetaLocked(cmd, m.Call, group, 1, pairs, world.RecordMeta{
		Actor:   string(m.Actor),
		Owner:   m.Owner,
		Stamp:   stamp.String(),
		TraceID: m.TraceID,
		SpanID:  m.SpanID,
	})
	if err != nil {
		return out, fmt.Errorf("补账补不进链：%w", err)
	}
	if err := k.clock.Save(); err != nil {
		return out, fmt.Errorf("记录已入链，但时钟存不下来：%w", err)
	}
	if err := k.chain.End(); err != nil {
		return out, fmt.Errorf("记录已入链，但记号删不掉：%w", err)
	}
	at, err := k.world.SaveBaseline(after)
	if err != nil {
		return out, fmt.Errorf("记录已入链，但基准存不下来：%w", err)
	}
	out.Time = at
	out.Seq = record.Seq
	out.Hash = record.Hash
	out.Stamp = record.Stamp
	return out, nil
}

func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func (k *K) readMaybe(path string) ([]byte, bool, error) {
	content, err := k.world.ReadBytes(path)
	if err == nil {
		return content, true, nil
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, world.ErrNotVisible) {
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("读 %s：%w", path, err)
}

func checkBase(path string, prior []byte, exists bool, base string) error {
	if base == "" {
		if exists {
			return fmt.Errorf("%w：%s 已经存在", ErrConflict, path)
		}
		return nil
	}
	if !exists {
		return fmt.Errorf("%w：%s 已经不在了", ErrConflict, path)
	}
	if Digest(prior) != base {
		return fmt.Errorf("%w：%s 已被改动", ErrConflict, path)
	}
	return nil
}

func (k *K) applyLocked(m Meta, ops []world.Op) (Receipt, error) {
	group := m.Group
	if group == "" {
		group = world.NewGroup()
	}
	cmd := m.Cmd
	if cmd == "" {
		cmd = describe(ops)
	}
	if err := k.chain.Begin(cmd); err != nil {
		return Receipt{}, fmt.Errorf("留不下记号，不动世界：%w", err)
	}
	pairs := make([]world.Pair, 0, len(ops))
	for i, op := range ops {
		inverse, err := op.Inverse(k.world)
		if err != nil {
			return Receipt{}, k.abort(pairs, fmt.Errorf("第 %d 条（%s）算不出逆元：%w", i+1, op.Kind, err))
		}
		if err := op.Apply(k.world); err != nil {
			return Receipt{}, k.abort(pairs, fmt.Errorf("第 %d 条（%s）执行失败：%w", i+1, op.Kind, err))
		}
		pairs = append(pairs, world.Pair{Forward: op, Inverse: inverse})
	}

	stamp := k.clock.Now()
	record, err := k.chain.AppendAtomMetaLocked(cmd, m.Call, group, 1, pairs, world.RecordMeta{
		Actor:   string(m.Actor),
		Owner:   m.Owner,
		Stamp:   stamp.String(),
		TraceID: m.TraceID,
		SpanID:  m.SpanID,
	})
	if err != nil {
		return Receipt{}, k.abort(pairs, fmt.Errorf("改完了但入不了链：%w", err))
	}
	if err := k.clock.Save(); err != nil {
		return Receipt{}, fmt.Errorf("记录已入链，但时钟存不下来：%w", err)
	}
	if err := k.chain.End(); err != nil {
		return Receipt{}, fmt.Errorf("记录已入链，但记号删不掉：%w", err)
	}
	return Receipt{
		Seq:     record.Seq,
		Hash:    record.Hash,
		Stamp:   record.Stamp,
		Changed: record.Paths(),
		TraceID: record.TraceID,
		SpanID:  record.SpanID,
	}, nil
}

func (k *K) abort(pairs []world.Pair, cause error) error {
	for i := len(pairs) - 1; i >= 0; i-- {
		if err := pairs[i].Inverse.Apply(k.world); err != nil {
			return fmt.Errorf("%w；回滚第 %d 条失败：%v（留下中断记号）", cause, i+1, err)
		}
	}
	if err := k.chain.End(); err != nil {
		return fmt.Errorf("%w（世界已回滚，但记号删不掉：%v）", cause, err)
	}
	return cause
}

func (k *K) withLock(fn func() error) error {
	return k.chain.WithWriteLock(fn)
}

func describe(ops []world.Op) string {
	if len(ops) == 1 {
		op := ops[0]
		if op.Path != "" {
			return fmt.Sprintf("%s %s", op.Kind, op.Path)
		}
		return string(op.Kind)
	}
	return fmt.Sprintf("%d 条指令", len(ops))
}
