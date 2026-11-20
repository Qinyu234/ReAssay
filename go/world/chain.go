package world

// 指令链：只追加的 JSONL，每条命令一行，每行带它以「正逆对」形式落下的全部指令。
//
// 逆元不是事后算的，是入链那一刻就写下来的——所以「可重建」不依赖现在的世界
// 还记得什么。

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// KindUndo 标记「这条记录本身是一次撤销」。
const KindUndo = "undo"

// Pair 是一条指令和它的逆元。
type Pair struct {
	Forward Op `json:"forward"`
	Inverse Op `json:"inverse"`
}

// Record 是一条被拦截的原子指令。
type Record struct {
	Seq   int64     `json:"seq"`
	At    time.Time `json:"at"`
	Cmd   string    `json:"cmd"`
	Pairs []Pair    `json:"pairs"`

	// Group / Stage 是复合命令的**动态对应**：`a && b` 拆成两个原子，
	// 两个原子共享一个 group，各自记自己第几段。撤销仍按 LIFO 逐条走，
	// 但事后查得到「这一串原子是同一次工具调用」。
	Group string `json:"group,omitempty"`
	Stage int    `json:"stage,omitempty"`

	// Kind 标出这条记录的特殊身份：普通写入留空，撤销写 "undo"。
	Kind string `json:"kind,omitempty"`
}

// Paths 返回这条记录动过的世界路径（去重、保持顺序）。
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

// Chain 是指令链。
type Chain struct {
	path string
}

// OpenChain 打开（必要时创建）状态根下的指令链。
func OpenChain(stateRoot string) (*Chain, error) {
	if err := os.MkdirAll(stateRoot, 0o755); err != nil {
		return nil, err
	}
	return &Chain{path: filepath.Join(stateRoot, "chain.jsonl")}, nil
}

// Path 是链文件的位置。
func (c *Chain) Path() string { return c.path }

// Interrupt 是「正在动世界」的记号。
type Interrupt struct {
	At  time.Time `json:"at"`
	Cmd string    `json:"cmd"`
}

// pendingPath 是记号的位置，和链放一起。
func (c *Chain) pendingPath() string {
	return filepath.Join(filepath.Dir(c.path), "pending.json")
}

// Begin 在真正动世界之前留一个记号。
//
// 世界不是事务性的：改文件和入链是两步，中间被杀（断电、OOM、kill）就会
// 留下一个「改过、但链上没有」的改动——那种改动撤不回来，因为逆元根本没写下来。
// 这个记号不负责修，只负责让下次开机说得出上次断在哪条命令上。
//
// 留不下记号就不许动世界：拒绝一个写，比留下一个查不出的改动强。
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

// End 撤掉记号：世界已经改完并且入链了，或者确认一个字节都没动。
func (c *Chain) End() error {
	if err := os.Remove(c.pendingPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Interrupted 读上次没走完的记号。没有记号时 ok 为 false。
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

// Append 追加一条记录，返回带 seq 的那一行。一次写入 + fsync。
func (c *Chain) Append(cmd string, pairs []Pair) (Record, error) {
	return c.appendRecord(cmd, "", 0, "", pairs)
}

// AppendAtom 追加一条原子记录，并标注它属于哪个复合命令、第几段。
func (c *Chain) AppendAtom(cmd, group string, stage int, pairs []Pair) (Record, error) {
	return c.appendRecord(cmd, group, stage, "", pairs)
}

// appendRecord 是唯一的落盘入口：普通写入 kind 留空，撤销带 KindUndo。
func (c *Chain) appendRecord(cmd, group string, stage int, kind string, pairs []Pair) (Record, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, err
	}
	record := Record{
		Seq: int64(len(records)) + 1, At: time.Now(), Cmd: cmd,
		Pairs: pairs, Group: group, Stage: stage, Kind: kind,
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

// Records 读整条链。
func (c *Chain) Records() ([]Record, error) {
	f, err := os.Open(c.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var records []Record
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var record Record
		if err := json.Unmarshal(line, &record); err != nil {
			return nil, fmt.Errorf("chain line %d: %w", len(records)+1, err)
		}
		records = append(records, record)
	}
	return records, scanner.Err()
}

// Undo 撤销最后一条记录。
func (c *Chain) Undo(w *World) (Record, error) {
	return c.UndoN(w, 1)
}

// Head 是链尾的 seq；链不存在或为空时是 0。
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

// Tail 是链尾那条记录；链为空时 ok 为 false。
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

// UndoGroup 只撤销链尾那一组：从尾部往前数，group 相同的连续记录。
//
// 组是「一次工具调用」的边界，所以按组撤只能从尾巴开始；中间那一组
// 的后面还压着别的改动，只撤它会留下一个不连续的世界。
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
		count++
	}
	if _, err := c.UndoN(w, count); err != nil {
		return 0, err
	}
	return count, nil
}

// UndoN 撤销最后 count 条记录：从后往前把逆元做一遍，再把「撤销」自己记成一笔。
//
// 记录里存的逆元就是当时算出来的那个，所以撤销不依赖现在的世界还记不记得；
// 但世界必须还在撤销前的那一态（链是线性的，只能从尾巴开始）。
func (c *Chain) UndoN(w *World, count int) (Record, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, err
	}
	if count <= 0 || count > len(records) {
		return Record{}, fmt.Errorf("只能撤销 1 到 %d 条，收到 %d", len(records), count)
	}
	undone := records[len(records)-count:]
	if err := c.Begin(fmt.Sprintf("undo %d", count)); err != nil {
		return Record{}, err
	}
	pairs := make([]Pair, 0, count)
	for index := len(undone) - 1; index >= 0; index-- {
		record := undone[index]
		for pair := len(record.Pairs) - 1; pair >= 0; pair-- {
			if err := record.Pairs[pair].Inverse.Apply(w); err != nil {
				// 记号留着：世界现在停在一半。
				return Record{}, fmt.Errorf("撤销 %s 失败：%w", record.Cmd, err)
			}
			pairs = append(pairs, Pair{
				Forward: record.Pairs[pair].Inverse,
				Inverse: record.Pairs[pair].Forward,
			})
		}
	}
	record, err := c.appendRecord(fmt.Sprintf("undo %d", count), "", 0, KindUndo, pairs)
	if err != nil {
		return Record{}, err
	}
	return record, c.End()
}
