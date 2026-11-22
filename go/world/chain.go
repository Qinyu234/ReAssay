package world

// 指令链：只追加的 JSONL，每条命令一行，每行带它以「正逆对」形式落下的全部指令。
//
// 逆元不是事后算的，是入链那一刻就写下来的——所以「可重建」不依赖现在的世界
// 还记得什么。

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

// KindUndo 标记「这条记录本身是一次撤销」。
const KindUndo = "undo"

// ErrLegacyChain 表示链里出现了没有 Hash 的旧格式记录。
//
// 迁移方案选了 (A) 拒绝：没有哈希前缀的记录无法与「攻击者删掉 hash 字段」
// 区分，一旦接受就等于给整条链留了降级开关。
var ErrLegacyChain = errors.New("chain contains a legacy record without a hash")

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

	// Call 是模型那一次工具调用的 id。撤销记录留空：撤销不是模型声称
	// 的那次调用。空串时省略，旧记录的字节与 Hash 因此保持不变。
	Call string `json:"call,omitempty"`

	// Kind 标出这条记录的特殊身份：普通写入留空，撤销写 "undo"。
	Kind string `json:"kind,omitempty"`

	// Actor 是「谁改的」：human / model / external。由写入口给，不由调用方猜。
	Actor string `json:"actor,omitempty"`
	// Owner 是发起这次改动的执行体的不可变 id（spawn 时分配）。人工与补账为空。
	Owner string `json:"owner,omitempty"`
	// Stamp 是混合逻辑时钟戳（见 hlc）：跨设备追加时用它排因果顺序。
	Stamp string `json:"stamp,omitempty"`

	// Prev 是前一条记录的 Hash；第一条为空串。
	Prev string `json:"prev,omitempty"`
	// Hash 是本记录的摘要。它不参与自己的摘要计算（见 digest）。
	Hash string `json:"hash,omitempty"`
}

// RecordMeta 是记录里「谁、哪次执行、什么逻辑时刻」三个字段。
//
// 零值表示「没有这层信息」：老记录、以及还没接归因的写入都长这样。
// 三个字段都 omitempty，所以零值记录序列化后与引入它们之前逐字节相同。
type RecordMeta struct {
	Actor string
	Owner string
	Stamp string
}

// recordDigestInput 是 Hash 的**精确输入**：除 Hash 外的全部字段，顺序与
// Record 的声明顺序一致（seq, at, cmd, pairs, group, stage, call, kind, prev）。
//
// 用显式影子结构而不是「把 Hash 清空再 Marshal」：后者只是碰巧依赖
// `omitempty` 把空 Hash 省掉，改一下 tag 摘要就变了。这里字段根本不存在。
// Record 里没有 map，所以 json.Marshal 的输出是确定的。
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

// digest 把记录序列化成规范 JSON（不含 Hash 字段），sha256 后 hex 编码。
//
// 输入里没有分隔符，只有 JSON 自身的标点；嵌套的 Op 也是结构体（字段顺序
// 固定），没有 map。输出不含换行，也不使用 map 的键排序。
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
	return c.appendRecord(cmd, "", "", 0, "", RecordMeta{}, pairs)
}

// AppendAtom 追加一条原子记录，并标注它属于哪个复合命令、第几段，
// 以及模型那一次工具调用的 id（call 为空表示不是工具调用）。
func (c *Chain) AppendAtom(cmd, call, group string, stage int, pairs []Pair) (Record, error) {
	return c.appendRecord(cmd, call, group, stage, "", RecordMeta{}, pairs)
}

// AppendAtomMeta 同 AppendAtom，另外写下「谁改的、哪次执行、什么逻辑时刻」。
func (c *Chain) AppendAtomMeta(cmd, call, group string, stage int, pairs []Pair, meta RecordMeta) (Record, error) {
	return c.appendRecord(cmd, call, group, stage, "", meta, pairs)
}

// appendRecord 是唯一的落盘入口：普通写入 kind 留空，撤销带 KindUndo。
//
// 写之前先验证整条旧链：不把新记录锚在一条已经被改过的链上。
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
	// 撤销记录必须落在自己的组里：UndoGroup 按「尾部连续的相同 group」计数，
	// 若撤销记录共用空 group（普通写未分组时的值），连续两次 undo 就会被
	// 当成一组，一次撤掉两步——那是重做，不是撤销。
	//
	// 唯一性在这里保证而不是在 UndoN：appendRecord 是唯一落盘入口，Seq 严格
	// 递增（verifyRecords 保证），用 Seq 拼出的组名不会重复。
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

// Records 读整条链。
//
// 旧格式（记录没有 Hash）在这里直接拒绝，不返回「未验证前缀」：见
// ErrLegacyChain。这样所有调用方——撤销、追加、列链——都不可能悄悄
// 消费一条无法验证的链。
//
// 用 json.Decoder 顺序读，不用 bufio.Scanner：一条记录没有行长上限。这不是
// 洁癖——一次 `npm install` 新增一万个文件就是一条 17 MB 的记录，Scanner 的
// 16 MiB 上限会让整条链从此读不出来（Append/Undo/Verify/上下文推导全先调这里），
// 也就是「装个依赖把工程锁死」。上限只能改成流式解析，不能改成更大的常数。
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

// Verify 从头走一遍链，检查：
//
//	(a) 每条 Hash 与重算的摘要一致；
//	(b) 每条 Prev 等于前一条的 Hash（第一条为空）；
//	(c) Seq 从 1 开始严格递增。
//
// 注意防护边界：Verify 只保证「现存的前缀自洽」。截断尾部会得到另一条
// 同样自洽、更短的链，它**发现不了**——截断和合法撤销在链文件里是同一个
// 形状。要发现截断，需要把 HeadHash 记在链文件之外再比对。
func (c *Chain) Verify() error {
	records, err := c.Records()
	if err != nil {
		return err
	}
	return verifyRecords(records)
}

// verifyRecords 是 Verify 的核心；Records 已经保证了每条都有 Hash。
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

// NewGroup 生成一个跨进程唯一的分组号。
//
// 会话日志可能横跨好几次运行，所以不能只用进程内计数器；随机 4 字节
// 也够用：分组号只用来事后把同一次工具调用的原子串起来，不承担安全职责。
func NewGroup() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "g" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return "g" + hex.EncodeToString(bytes[:])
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

// HeadHash 是链尾记录的 Hash；链为空时 ok 为 false。
//
// 它只是链文件里的值。要发现「截断尾部」这种攻击，调用方必须把
// (seq, hash) 记在链文件之外，下次拿 HeadHash 和它比对；只调 Verify
// 无法区分截断与合法撤销。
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
		// 空 group 是普通写入的「未分组」。撤销记录从 appendRecord 起一律有
		// 自己的组，但旧链里可能残留空组的撤销记录——一旦把它并进空组，
		// 一次 undo 就会把好几笔撤销当成一组重做。宁可在它前面停下。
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

// undoStep 是一条待应用的逆元：连带它来自哪条命令，以及用来抵消它的正元。
type undoStep struct {
	cmd     string
	inverse Op
	forward Op
}

// rollbackUndo 把已经应用的逆元按相反顺序用它们的正元抵消。
//
// 只在 Apply 意外失败（TOCTOU）时调用。回滚本身也可能失败（字节在检查与
// 执行之间被外部删掉），那时世界停在一半，调用方要把两个错误一起报出来。
func rollbackUndo(w *World, applied []undoStep) error {
	var errs []error
	for index := len(applied) - 1; index >= 0; index-- {
		if err := applied[index].forward.Apply(w); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", applied[index].cmd, err))
		}
	}
	return errors.Join(errs...)
}

// UndoN 撤销最后 count 条记录：从后往前把逆元做一遍，再把「撤销」自己记成一笔。
//
// 记录里存的逆元就是当时算出来的那个，所以撤销不依赖现在的世界还记不记得；
// 但世界必须还在撤销前的那一态（链是线性的，只能从尾巴开始）。
//
// 只保留一条路径：按顺序直接 Apply，失败就把已经成功的那几步反向抵消
// （rollbackUndo）。不另做预检——预检等于把 Apply 的前置条件再抄一份，
// 两套逻辑迟早会分叉；回滚同样只怕 TOCTOU，却只有一份真相。
func (c *Chain) UndoN(w *World, count int) (Record, error) {
	records, err := c.Records()
	if err != nil {
		return Record{}, err
	}
	if count <= 0 || count > len(records) {
		return Record{}, fmt.Errorf("只能撤销 1 到 %d 条，收到 %d", len(records), count)
	}
	// 撤销会按链里的逆元改世界。链被改过就一条都不许撤：宁可拒绝，
	// 也不要撤到错误的状态。
	if err := verifyRecords(records); err != nil {
		return Record{}, fmt.Errorf("指令链校验失败，拒绝撤销：%w", err)
	}
	undone := records[len(records)-count:]

	// 先摊平成应用顺序，再按这个顺序应用。失败时 applied 里就是已经
	// 生效的那几步，按相反顺序用它们的正元抵消。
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
				// 世界可能停在一半：记号故意留着，下次开机说得出断在哪。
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
	// 撤销不是模型声称的那次调用：call 留空。
	record, err := c.appendRecord(fmt.Sprintf("undo %d", count), "", "", 0, KindUndo, RecordMeta{}, pairs)
	if err != nil {
		return Record{}, err
	}
	return record, c.End()
}
