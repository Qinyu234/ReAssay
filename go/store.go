// 落盘：内容寻址的对象库 + 只增记录。标准库，无外部服务。
//
// 两条契约在 `FormatVersion` 上：
//   1. `<root>/format.json`  版本号 + 产品标识，`OpenStore` 第一件事就是验它；
//   2. `<root>/journal.jsonl` 一行一条 JSON，行内自带 `v` 与 `kind`。
//
// **不启动本程序也能读**：对象是原始字节、按 sha256 命名；记录是 JSONL。
// 因此这里不做任何压缩、不做自定义二进制、不把索引当唯一真相——
// 索引（`Journal` 的内存切片）是启动时扫日志重建出来的派生品。
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FormatVersion 是整个状态根的磁盘契约版本。改动会让旧构建误读新状态时，
// 必须 +1，并让旧构建明确报错而不是猜。**不做静默兼容。**
// v2: frames store forward/backward deltas, not a full file table per frame.
// A v1 reader would silently drop the deltas, so this must be a hard break.
const FormatVersion = 2

const (
	// FormatFile 与 JournalFile 是状态根下仅有的两个约定文件名。
	FormatFile  = "format.json"
	JournalFile = "journal.jsonl"
)

var (
	ErrNoBlob      = errors.New("no_such_blob")
	ErrCorrupt     = errors.New("corrupt_object")
	ErrFormat      = errors.New("unsupported_format")
	ErrBadRecord   = errors.New("bad_record")
	ErrMissingPin  = errors.New("missing_pinned_input")
	ErrMixedInput  = errors.New("mixed_input")
	ErrSameTool    = errors.New("no_variable_changed")
	ErrClaim       = errors.New("claim_rejected")
	ErrNotReplay   = errors.New("not_a_replay")
	ErrUnknownVar  = errors.New("unknown_variant")
	ErrUnsupported = errors.New("not_implemented")
)

// Format 是 format.json 的形状。
type Format struct {
	FormatVersion int    `json:"format_version"`
	Product       string `json:"product"`
	CreatedAt     int64  `json:"created_at"`
}

// ---------- 对象库 ----------

// Store 是内容寻址的字节库。同一个字节序列永远得到同一个 id，因此重复写入
// 是无操作，读取时可以按名字重新验哈希——被改过的对象不是证据。
type Store struct {
	root string
}

// OpenStore 打开（或初始化）一个状态根。已存在但版本不同的根直接拒绝。
func OpenStore(root string) (*Store, error) {
	objects := filepath.Join(root, "objects")
	if err := os.MkdirAll(objects, 0o755); err != nil {
		return nil, fmt.Errorf("create object dir: %w", err)
	}

	path := filepath.Join(root, FormatFile)
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		format := Format{FormatVersion: FormatVersion, Product: "reassay", CreatedAt: time.Now().Unix()}
		if err := writeJSONAtomic(path, format); err != nil {
			return nil, fmt.Errorf("write %s: %w", FormatFile, err)
		}
	case err != nil:
		return nil, err
	default:
		var format Format
		if err := json.Unmarshal(raw, &format); err != nil {
			return nil, fmt.Errorf("%w: %s is not JSON: %v", ErrFormat, FormatFile, err)
		}
		if format.FormatVersion != FormatVersion {
			return nil, fmt.Errorf("%w: on disk v%d, this build reads v%d",
				ErrFormat, format.FormatVersion, FormatVersion)
		}
	}
	return &Store{root: root}, nil
}

// Root 是状态根，报告里要给出它，用户才能自己去翻。
func (s *Store) Root() string { return s.root }

// ObjectPath 用两字符分桶，避免单目录塞满。
func (s *Store) ObjectPath(id string) string {
	if len(id) < 2 {
		return filepath.Join(s.root, "objects", id)
	}
	return filepath.Join(s.root, "objects", id[:2], id)
}

// Put 写入并返回 id。已存在即无操作——内容寻址下"同一份"不需要第二份。
func (s *Store) Put(b []byte) (string, error) {
	sum := sha256.Sum256(b)
	id := hex.EncodeToString(sum[:])

	path := s.ObjectPath(id)
	if _, err := os.Stat(path); err == nil {
		return id, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := writeFileAtomic(path, b); err != nil {
		return "", err
	}
	return id, nil
}

// Get 读出并**按名字复验哈希**。名字与内容对不上就是损坏，不返回数据。
func (s *Store) Get(id string) ([]byte, error) {
	b, err := os.ReadFile(s.ObjectPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNoBlob, id)
	}
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != id {
		return nil, fmt.Errorf("%w: %s hashes to %s", ErrCorrupt, id, got)
	}
	return b, nil
}

// Has 只判存在，不验内容——用于廉价的分支判断，验内容一律走 Get。
func (s *Store) Has(id string) bool {
	_, err := os.Stat(s.ObjectPath(id))
	return err == nil
}

// ---------- 只增记录 ----------

// recordHeader 只解出判别字段，再按 kind 解成具体类型。
type recordHeader struct {
	V    int    `json:"v"`
	Kind string `json:"kind"`
}

// Change 是一条 diff：路径从 Before 变到 After（两个都是 blob id）。
// Before=="" 表示新增，After=="" 表示删除。两列都不允许"没有"这一档。
type Change struct {
	Path   string `json:"path"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}

// Invert 是严格逆元。逆元缺失是错误而非特性：写不成一条逆指令就换容器，
// 不允许留下一条无法撤回的 forward。
func (c Change) Invert() Change { return Change{Path: c.Path, Before: c.After, After: c.Before} }

// SnapshotRecord 是链上的一帧，**通常不存全量世界**：
//
//   - 锚点帧（seed）存一次 Files: 路径 -> blob id，作为重放起点；
//   - 之后每帧只存 Forward（做了什么）与 Backward（怎么撤回去）两列 diff，
//     以及编译后的 Instruction。当前世界靠从锚点重放 Forward 重建。
//
// 这正是维护两列的意义；若每帧都存全量再事后比较，两列就白维护了。
type SnapshotRecord struct {
	V           int               `json:"v"`
	Kind        string            `json:"kind"`
	ID          string            `json:"id"`
	Parent      string            `json:"parent"`
	At          int64             `json:"at"`
	Origin      string            `json:"origin"`
	Instruction string            `json:"instruction,omitempty"`
	Files       map[string]string `json:"files,omitempty"`
	Forward     []Change          `json:"forward,omitempty"`
	Backward    []Change          `json:"backward,omitempty"`
}

// RunRecord 一条臂的一次运行。`Samples` 里同时有输入与输出 blob，
// 这就是 replay 能"沿用父线那一份观察"的全部依据。
type RunRecord struct {
	V           int           `json:"v"`
	Kind        string        `json:"kind"`
	RunID       string        `json:"run_id"`
	Checkpoint  string        `json:"checkpoint"`
	Arm         string        `json:"arm"`
	Tool        string        `json:"tool"`
	Capability  string        `json:"capability"`
	Mode        Mode          `json:"mode"`
	InputOrigin string        `json:"input_origin"`
	Samples     []Observation `json:"samples"`
	At          int64         `json:"at"`
}

// ConclusionRecord 一次回测的结论。**没有结论时就不写这一条**——
// "不可复现"不是一条结论，是拒绝下结论。
type ConclusionRecord struct {
	V          int        `json:"v"`
	Kind       string     `json:"kind"`
	RunID      string     `json:"run_id"`
	Conclusion Conclusion `json:"conclusion"`
	At         int64      `json:"at"`
}

const (
	KindSnapshot   = "snapshot"
	KindRun        = "run"
	KindGrant      = "grant"
	KindConclusion = "conclusion"
)

// Journal 是 journal.jsonl 的读写面：写是追加，读是启动时整扫。
// 内存里的切片是**索引，不是真相**；删掉它重新扫一遍就能重建。
type Journal struct {
	path string
	mu   sync.Mutex

	snapshots   []SnapshotRecord
	runs        []RunRecord
	grants      []Grant
	conclusions []ConclusionRecord

	// projected 是启动时重放 forward 表得到的当前世界。它是**派生量**：
	// 删掉重新扫一遍就能重建，磁盘上的真相只有 append-only 的那些行。
	projected map[string]string
}

func applyChange(files map[string]string, change Change) {
	if change.After == "" {
		delete(files, change.Path)
		return
	}
	files[change.Path] = change.After
}

func (j *Journal) applyFrame(frame SnapshotRecord) {
	if j.projected == nil {
		j.projected = map[string]string{}
	}
	if frame.Files != nil { // 锚点：重放起点
		j.projected = make(map[string]string, len(frame.Files))
		for key, blob := range frame.Files {
			j.projected[key] = blob
		}
		return
	}
	for _, change := range frame.Forward {
		applyChange(j.projected, change)
	}
}

// Projected 返回当前世界（副本）。调用方改它不会污染索引。
func (j *Journal) Projected() map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make(map[string]string, len(j.projected))
	for key, blob := range j.projected {
		out[key] = blob
	}
	return out
}

// SeekPlan 是一次只读定位走过的路。time travel 的语义不是"给 id 查表"，
// 而是"找到最近的检查点，再选较短的方向重放过去"。
type SeekPlan struct {
	Anchor int    // 起点检查点帧序号
	Target int    // 目标帧序号
	Dir    string // forward | backward
	Steps  int    // 重放了几帧
}

// seekLocked 是真正的双向定位：
//
//   - forward：从目标之前最近的检查点，逐帧应用 Forward；
//   - backward：从目标之后最近的检查点，逆序应用各帧的 Backward；
//   - 两边都有时选步数少的一侧。检查点是缓存，多几条只省步数，不改变语义。
//
// 调用方持锁；不额外存任何一份目标帧的全量。
func copyFiles(files map[string]string) map[string]string {
	out := make(map[string]string, len(files))
	for key, blob := range files {
		out[key] = blob
	}
	return out
}

// nearestCheckpoints 找目标前后各一个最近的检查点（-1 表示该侧没有）。
func (j *Journal) nearestCheckpoints(target int) (int, int) {
	before, after := -1, -1
	for i, frame := range j.snapshots {
		if frame.Files == nil {
			continue
		}
		if i <= target {
			before = i
		} else if after == -1 {
			after = i
		}
	}
	return before, after
}

func (j *Journal) replayForward(from, target int) map[string]string {
	out := copyFiles(j.snapshots[from].Files)
	for i := from + 1; i <= target; i++ {
		for _, change := range j.snapshots[i].Forward {
			applyChange(out, change)
		}
	}
	return out
}

func (j *Journal) replayBackward(from, target int) map[string]string {
	out := copyFiles(j.snapshots[from].Files)
	for i := from; i > target; i-- {
		for _, change := range j.snapshots[i].Backward {
			applyChange(out, change)
		}
	}
	return out
}

func (j *Journal) seekLocked(target int) (map[string]string, SeekPlan, error) {
	if target < 0 || target >= len(j.snapshots) {
		return nil, SeekPlan{}, fmt.Errorf("frame %d out of range (0..%d)", target, len(j.snapshots)-1)
	}
	before, after := j.nearestCheckpoints(target)
	if before < 0 && after < 0 {
		return nil, SeekPlan{}, fmt.Errorf("no checkpoint in the chain")
	}
	if before >= 0 && (after < 0 || target-before <= after-target) {
		return j.replayForward(before, target),
			SeekPlan{before, target, "forward", target - before}, nil
	}
	return j.replayBackward(after, target),
		SeekPlan{after, target, "backward", after - target}, nil
}

func (j *Journal) Seek(target int) (map[string]string, SeekPlan, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.seekLocked(target)
}

// FrameFiles 是 Seek 的便利包装，供只需那一帧世界的调用方使用。
func (j *Journal) FrameFiles(index int) map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	files, _, err := j.seekLocked(index)
	if err != nil {
		return map[string]string{}
	}
	return files
}

// FrameFilesAll 一次性算出每一帧的世界。按帧序前向走一遍即可：遇到锚点就
// 重置为世界快照，否则在该帧的 Forward 上累积。这与逐帧独立重放语义等价，
// 但只是一次 O(n) 扫描——逐帧 FrameFiles(i) 会是 O(n²)，列全表时尤其明显。
// HTTP 的 /v1/snapshots 列全表，是该优化最直接的受益者。
func (j *Journal) FrameFilesAll() []map[string]string {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]map[string]string, len(j.snapshots))
	cur := map[string]string{}
	for i, frame := range j.snapshots {
		if frame.Files != nil { // 锚点：重置重放起点
			cur = copyFiles(frame.Files)
		} else {
			for _, change := range frame.Forward {
				applyChange(cur, change)
			}
		}
		out[i] = copyFiles(cur)
	}
	return out
}

// OpenJournal 打开并扫一遍。遇到不认识的版本或 kind 直接报错：
// 猜着读一份更新的日志，比读不出来更危险。
func OpenJournal(path string) (*Journal, error) {
	j := &Journal{path: path}
	if err := j.scan(); err != nil {
		return nil, err
	}
	return j, nil
}

func (j *Journal) Path() string { return j.path }

func (j *Journal) scan() error {
	file, err := os.Open(j.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for line := 1; scanner.Scan(); line++ {
		raw := scanner.Bytes()
		if len(raw) == 0 {
			continue
		}
		if err := j.index(raw); err != nil {
			return fmt.Errorf("%s:%d: %w", JournalFile, line, err)
		}
	}
	return scanner.Err()
}

func (j *Journal) index(raw []byte) error {
	var header recordHeader
	if err := json.Unmarshal(raw, &header); err != nil {
		return fmt.Errorf("%w: %v", ErrBadRecord, err)
	}
	if header.V != FormatVersion {
		return fmt.Errorf("%w: record v%d, this build reads v%d", ErrBadRecord, header.V, FormatVersion)
	}

	switch header.Kind {
	case KindSnapshot:
		var record SnapshotRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.snapshots = append(j.snapshots, record)
		j.applyFrame(record)
	case KindRun:
		var record RunRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.runs = append(j.runs, record)
	case KindGrant:
		var record Grant
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.grants = append(j.grants, record)
	case KindConclusion:
		var record ConclusionRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		j.conclusions = append(j.conclusions, record)
	default:
		return fmt.Errorf("%w: unknown kind %q", ErrBadRecord, header.Kind)
	}
	return nil
}

// Append 追加一条记录并同步落盘。先落盘再更新内存索引：
// 反过来的话，一次失败的写入会让索引里出现磁盘上不存在的记录。
func (j *Journal) Append(record any) error {
	// 每个记录类型都自带 v/kind；由构造器负责填，这里只负责写。
	body, err := json.Marshal(record)
	if err != nil {
		return err
	}
	body = append(body, '\n')

	j.mu.Lock()
	defer j.mu.Unlock()

	file, err := os.OpenFile(j.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(body); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return j.index(body)
}

// ---------- 索引查询 ----------

func (j *Journal) Snapshots() []SnapshotRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]SnapshotRecord(nil), j.snapshots...)
}

func (j *Journal) Runs() []RunRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]RunRecord(nil), j.runs...)
}

func (j *Journal) Conclusions() []ConclusionRecord {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]ConclusionRecord(nil), j.conclusions...)
}

func (j *Journal) Grants() []Grant {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]Grant(nil), j.grants...)
}

// Snapshot 按 id 取一帧。
func (j *Journal) Snapshot(id string) (SnapshotRecord, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, record := range j.snapshots {
		if record.ID == id {
			return record, true
		}
	}
	return SnapshotRecord{}, false
}

// LatestSnapshot 取最后一帧；没有就不返回。
func (j *Journal) LatestSnapshot() (SnapshotRecord, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if len(j.snapshots) == 0 {
		return SnapshotRecord{}, false
	}
	return j.snapshots[len(j.snapshots)-1], true
}

// FactualRun 取某帧上"事实臂"的记录（replay 的输入就是从这里钉住的）。
func (j *Journal) FactualRun(checkpoint string) (RunRecord, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	for i := len(j.runs) - 1; i >= 0; i-- {
		record := j.runs[i]
		if record.Checkpoint == checkpoint && record.Arm == ArmBaseline {
			return record, true
		}
	}
	return RunRecord{}, false
}

// ---------- 原子写 ----------

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".partial-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func writeJSONAtomic(path string, value any) error {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(body, '\n'))
}
