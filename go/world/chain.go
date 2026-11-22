package world

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const KindUndo = "undo"

var ErrLegacyChain = errors.New("chain contains a legacy record without a hash")

type Pair struct {
	Forward Op `json:"forward"`
	Inverse Op `json:"inverse"`
}

type Record struct {
	Seq   int64     `json:"seq"`
	At    time.Time `json:"at"`
	Cmd   string    `json:"cmd"`
	Pairs []Pair    `json:"pairs"`

	Group string `json:"group,omitempty"`
	Stage int    `json:"stage,omitempty"`

	Call string `json:"call,omitempty"`

	Kind string `json:"kind,omitempty"`

	Actor string `json:"actor,omitempty"`
	Owner string `json:"owner,omitempty"`
	Stamp string `json:"stamp,omitempty"`

	Prev string `json:"prev,omitempty"`
	Hash string `json:"hash,omitempty"`
}

type RecordMeta struct {
	Actor string
	Owner string
	Stamp string
}

type recordDigestInput struct {
	Seq   int64     `json:"seq"`
	At    time.Time `json:"at"`
	Cmd   string    `json:"cmd"`
	Pairs []Pair    `json:"pairs"`
	Group string    `json:"group,omitempty"`
	Stage int       `json:"stage,omitempty"`
	Call  string    `json:"call,omitempty"`
	Kind  string    `json:"kind,omitempty"`
	Actor string    `json:"actor,omitempty"`
	Owner string    `json:"owner,omitempty"`
	Stamp string    `json:"stamp,omitempty"`
	Prev  string    `json:"prev,omitempty"`
}

func (r Record) digest() (string, error) {
	input, err := json.Marshal(recordDigestInput{
		Seq:   r.Seq,
		At:    r.At,
		Cmd:   r.Cmd,
		Pairs: r.Pairs,
		Group: r.Group,
		Stage: r.Stage,
		Call:  r.Call,
		Kind:  r.Kind,
		Actor: r.Actor,
		Owner: r.Owner,
		Stamp: r.Stamp,
		Prev:  r.Prev,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(input)
	return hex.EncodeToString(sum[:]), nil
}

func (r Record) Paths() []string {
	seen := make(map[string]bool)
	var out []string
	add := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		out = append(out, path)
	}
	for _, pair := range r.Pairs {
		add(pair.Forward.Path)
		add(pair.Forward.Src)
		add(pair.Forward.Dst)
	}
	return out
}

type Chain struct {
	path string
}

func OpenChain(stateRoot string) (*Chain, error) {
	if err := os.MkdirAll(stateRoot, 0o755); err != nil {
		return nil, err
	}
	return &Chain{path: filepath.Join(stateRoot, "chain.jsonl")}, nil
}

func (c *Chain) Path() string { return c.path }

type Interrupt struct {
	At  time.Time `json:"at"`
	Cmd string    `json:"cmd"`
}

func (c *Chain) pendingPath() string {
	return filepath.Join(filepath.Dir(c.path), "pending.json")
}

func (c *Chain) Begin(cmd string) error {
	line, err := json.Marshal(Interrupt{At: time.Now(), Cmd: cmd})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(c.pendingPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

func (c *Chain) End() error {
	if err := os.Remove(c.pendingPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (c *Chain) Interrupted() (Interrupt, bool, error) {
	line, err := os.ReadFile(c.pendingPath())
	if os.IsNotExist(err) {
		return Interrupt{}, false, nil
	}
	if err != nil {
		return Interrupt{}, false, err
	}
	var interrupt Interrupt
	if err := json.Unmarshal(line, &interrupt); err != nil {
		return Interrupt{}, false, fmt.Errorf("pending.json: %w", err)
	}
	return interrupt, true, nil
}

func (c *Chain) Append(cmd string, pairs []Pair) (Record, error) {
	return c.appendRecord(cmd, "", "", 0, "", RecordMeta{}, pairs)
}

func (c *Chain) AppendAtom(cmd, call, group string, stage int, pairs []Pair) (Record, error) {
	return c.appendRecord(cmd, call, group, stage, "", RecordMeta{}, pairs)
}

func (c *Chain) AppendAtomMeta(cmd, call, group string, stage int, pairs []Pair, meta RecordMeta) (Record, error) {
	return c.appendRecord(cmd, call, group, stage, "", meta, pairs)
}

func (c *Chain) appendRecord(cmd, call, group string, stage int, kind string, meta RecordMeta, pairs []Pair) (Record, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, err
	}
	if err := verifyRecords(records); err != nil {
		return Record{}, fmt.Errorf("拒绝向校验失败的链追加：%w", err)
	}
	prev := ""
	if len(records) > 0 {
		prev = records[len(records)-1].Hash
	}
	record := Record{
		Seq: int64(len(records)) + 1, At: time.Now(), Cmd: cmd,
		Pairs: pairs, Group: group, Stage: stage, Call: call, Kind: kind,
		Actor: meta.Actor, Owner: meta.Owner, Stamp: meta.Stamp, Prev: prev,
	}
	if kind == KindUndo && record.Group == "" {
		record.Group = fmt.Sprintf("undo@%d", record.Seq)
	}
	hash, err := record.digest()
	if err != nil {
		return Record{}, err
	}
	record.Hash = hash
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

func (c *Chain) Records() ([]Record, error) {
	f, err := os.Open(c.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	decoder := json.NewDecoder(bufio.NewReaderSize(f, 64*1024))
	var records []Record
	for {
		var record Record
		if err := decoder.Decode(&record); err != nil {
			if errors.Is(err, io.EOF) {
				return records, nil
			}
			return nil, fmt.Errorf("chain 第 %d 条读不出来（记录必须是 JSONL，且每条都完整）：%w", len(records)+1, err)
		}
		if record.Hash == "" {
			return nil, fmt.Errorf("%w: 第 %d 条 (seq %d)", ErrLegacyChain, len(records)+1, record.Seq)
		}
		records = append(records, record)
	}
}

func (c *Chain) Verify() error {
	records, err := c.Records()
	if err != nil {
		return err
	}
	return verifyRecords(records)
}

func verifyRecords(records []Record) error {
	prev := ""
	for index, record := range records {
		line := index + 1
		wantSeq := int64(line)
		if record.Seq != wantSeq {
			return fmt.Errorf("chain line %d: seq = %d, want %d", line, record.Seq, wantSeq)
		}
		if record.Hash == "" {
			return fmt.Errorf("%w: line %d (seq %d)", ErrLegacyChain, line, record.Seq)
		}
		if record.Prev != prev {
			return fmt.Errorf("chain line %d (seq %d): prev = %q, want %q", line, record.Seq, record.Prev, prev)
		}
		hash, err := record.digest()
		if err != nil {
			return fmt.Errorf("chain line %d (seq %d): %w", line, record.Seq, err)
		}
		if hash != record.Hash {
			return fmt.Errorf("chain line %d (seq %d): hash = %s, recomputed %s", line, record.Seq, record.Hash, hash)
		}
		prev = record.Hash
	}
	return nil
}

func NewGroup() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "g" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return "g" + hex.EncodeToString(bytes[:])
}

func (c *Chain) Undo(w *World) (Record, error) {
	return c.UndoN(w, 1)
}

func (c *Chain) Head() (int64, error) {
	records, err := c.Records()
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}
	return records[len(records)-1].Seq, nil
}

func (c *Chain) HeadHash() (string, bool, error) {
	records, err := c.Records()
	if err != nil {
		return "", false, err
	}
	if len(records) == 0 {
		return "", false, nil
	}
	return records[len(records)-1].Hash, true, nil
}

func (c *Chain) Tail() (Record, bool, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, false, err
	}
	if len(records) == 0 {
		return Record{}, false, nil
	}
	return records[len(records)-1], true, nil
}

func (c *Chain) UndoGroup(w *World, group string) (int, error) {
	records, err := c.Records()
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, fmt.Errorf("链是空的")
	}
	if tail := records[len(records)-1].Group; tail != group {
		return 0, fmt.Errorf("组 %s 不在链尾，不能只撤它", group)
	}
	count := 0
	for index := len(records) - 1; index >= 0 && records[index].Group == group; index-- {
		if group == "" && records[index].Kind == KindUndo {
			break
		}
		count++
	}
	if count == 0 {
		return 0, fmt.Errorf("组 %q 里没有可撤的普通记录（撤销记录有自己的组，请整组撤它）", group)
	}
	if _, err := c.UndoN(w, count); err != nil {
		return 0, err
	}
	return count, nil
}

type undoStep struct {
	cmd     string
	inverse Op
	forward Op
}

func rollbackUndo(w *World, applied []undoStep) error {
	var errs []error
	for index := len(applied) - 1; index >= 0; index-- {
		if err := applied[index].forward.Apply(w); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", applied[index].cmd, err))
		}
	}
	return errors.Join(errs...)
}

func (c *Chain) UndoN(w *World, count int) (Record, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, err
	}
	if count <= 0 || count > len(records) {
		return Record{}, fmt.Errorf("只能撤销 1 到 %d 条，收到 %d", len(records), count)
	}
	if err := verifyRecords(records); err != nil {
		return Record{}, fmt.Errorf("指令链校验失败，拒绝撤销：%w", err)
	}
	undone := records[len(records)-count:]

	steps := make([]undoStep, 0, count)
	for index := len(undone) - 1; index >= 0; index-- {
		record := undone[index]
		for pair := len(record.Pairs) - 1; pair >= 0; pair-- {
			steps = append(steps, undoStep{
				cmd:     record.Cmd,
				inverse: record.Pairs[pair].Inverse,
				forward: record.Pairs[pair].Forward,
			})
		}
	}

	if err := c.Begin(fmt.Sprintf("undo %d", count)); err != nil {
		return Record{}, err
	}
	pairs := make([]Pair, 0, len(steps))
	applied := make([]undoStep, 0, len(steps))
	for _, step := range steps {
		if err := step.inverse.Apply(w); err != nil {
			original := fmt.Errorf("撤销 %s 失败：%w", step.cmd, err)
			if rollbackErr := rollbackUndo(w, applied); rollbackErr != nil {
				return Record{}, fmt.Errorf("%w；回滚也失败（世界可能停在半途，pending.json 保留）：%v", original, rollbackErr)
			}
			if endErr := c.End(); endErr != nil {
				return Record{}, fmt.Errorf("%w；回滚成功但清不掉撤销记号：%v", original, endErr)
			}
			return Record{}, original
		}
		applied = append(applied, step)
		pairs = append(pairs, Pair{Forward: step.inverse, Inverse: step.forward})
	}
	record, err := c.appendRecord(fmt.Sprintf("undo %d", count), "", "", 0, KindUndo, RecordMeta{}, pairs)
	if err != nil {
		return Record{}, err
	}
	return record, c.End()
}
