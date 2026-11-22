// Package kernel 是唯一的写入口：所有改动世界的事都从这里过。
//
// 它只认三样东西：指令（world.Op）、元数据（谁、哪次执行、什么逻辑时刻）、链。
// 它不认识会话、模型、座位、HTTP——那些是上层的事。
//
// 实现上有四层保护：
//  1. 进程内一把互斥，进程间一个文件锁（.reassay/lock）；
//  2. 组内原子：每条指令先算逆元再应用，任何一条失败就按逆序回滚；
//  3. 先记账后改世界：链的 Begin 落不下就不动世界；
//  4. 每条记录带 actor/owner/stamp，由这里给，不由调用方猜。
//
// 为什么回滚要做：一次工具调用可能拆成几条指令（`mkdir -p a/b/c`）。现在的
// 做法是「中途失败就留个脏标记」，那等于把一致性推给下次开机。这里改成当场
// 回滚：要么整组生效并入链，要么世界一个字节都不变。
package kernel

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"reassay/hlc"
	"reassay/world"
)

// Actor 是「谁改的」。写入口必须被告知，不做推断。
type Actor string

const (
	// ActorHuman 是人在界面上直接做的改动。
	ActorHuman Actor = "human"
	// ActorModel 是模型通过工具调用做的改动。
	ActorModel Actor = "model"
	// ActorExternal 是模型之外的程序（IDE、gofmt、git）留下的改动，补账时用。
	ActorExternal Actor = "external"
)

// ErrConflict 表示「你读到的版本已经不是现在的版本」。
//
// HTTP 层把它映射成 409：不覆盖别人没给你看的版本，也不替用户猜谁赢。
var ErrConflict = errors.New("版本冲突")

// ErrNoActor 表示调用方没说是谁改的。
var ErrNoActor = errors.New("没有 actor：写入口不接受匿名改动")

// Meta 是一次写入的元数据。
type Meta struct {
	Actor Actor
	// Owner 是执行体的不可变 id（spawn 时分配）；人工与补账为空。
	Owner string
	// Call 是模型那一次工具调用的 id；非模型路径为空。
	Call string
	// Group 是一次执行的分组号，撤销的单位；空则由这里生成。
	Group string
	// Cmd 是给人看的命令原文；空则由这里生成。
	Cmd string
}

// Receipt 是一次写入的回执。
type Receipt struct {
	Seq     int64
	Hash    string
	Stamp   string
	Changed []string
}

// K 是一个打开的写入口。
type K struct {
	mu    sync.Mutex
	world *world.World
	chain *world.Chain
	clock *hlc.Clock
	lock  locker
}

// lockTimeout 是等跨进程锁的上限。单写者（D2）下不该等这么久，
// 所以超过它基本意味着有别的进程卡住了，应该报错而不是无限等。
const lockTimeout = 5 * time.Second

// Open 打开一个工程的写入口：世界、链、逻辑时钟、跨进程锁。
//
// 链在打开时就校验一遍：不把新记录锚在一条已经被改过的链上。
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
	node, err := nodeID(state)
	if err != nil {
		return nil, fmt.Errorf("kernel: 节点标识：%w", err)
	}
	clock, err := hlc.New(node, filepath.Join(state, "hlc.json"))
	if err != nil {
		return nil, fmt.Errorf("kernel: 时钟：%w", err)
	}
	return &K{
		world: w,
		chain: chain,
		clock: clock,
		lock:  newLocker(filepath.Join(state, "lock")),
	}, nil
}

// World 给只读查询用（列文件、读字节）。写不许走它。
func (k *K) World() *world.World { return k.world }

// Chain 给只读查询用（列记录、读一条）。写不许走它。
func (k *K) Chain() *world.Chain { return k.chain }

// Capture 拍一张当前世界的快照。读操作，不过门。
func (k *K) Capture() (*world.Snapshot, error) { return k.world.Capture() }

// Interrupted 报告上次是否有写入停在半路（有记号、没入链）。
func (k *K) Interrupted() (world.Interrupt, bool, error) { return k.chain.Interrupted() }

// Apply 执行一组指令：要么整组生效并入链，要么世界一个字节都不变。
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

// WriteFile 是「受控保存」：只有当你读到的版本就是现在的版本时才写。
//
// base 是那次读到的内容摘要（Digest）。空串表示「这个文件必须还不存在」。
// 不一致就返回 ErrConflict，世界不动、链不增。
//
// 写入总是**最小差异**（fs.splice），除非差异窗口借不到邻居字节（文件被改空）。
// 内容完全相同时不产生记录——保存没有改动，不该在链上留一条空转。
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

// SyncReceipt 是一次对账的结果。
//
// Seq 为 0 表示这次没有产生记录：要么刚建立基准，要么磁盘上一个字节都没变。
type SyncReceipt struct {
	Created bool  // 本次刚建立基准
	Time    int64 // 基准时间
	Changed int
	Added   int
	Removed int
	Pairs   int
	Seq     int64
	Hash    string
	Stamp   string
}

// Reconcile 把外部程序（IDE、gofmt、git）改在磁盘上的东西补进链。
//
// 它和 Apply 是同一扇门的两面：Apply 收指令、自己改世界；Reconcile 收的是
// 「世界已经改完了」这个事实，只补记录、不重放。两件事都必须在这里做，因为
// 两者都要在同一个临界区里读基准、拍快照、写链、存基准——放到 host 里做，
// 两个并发请求就会各自拍一张快照，后一张的前像还是前一张的旧基准。
//
// 唯一的例外是删除：已经不在磁盘上的文件要先写回前像再走 rm（字节进隐藏集），
// 那是 world.MergeExternal 的动作，也在这个临界区里。所以「只有 kernel 改世界」
// 是一条不靠自觉的规则：host 拿到的 *world.World 只能读。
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
		// 基准坏了不能假装没有：那会把上次之后的所有改动当成新增重记一遍。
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

	// 先留记号再动世界：MergeExternal 记录删除时会写文件。留不下记号就
	// 一个字节都不动——那正是「改了却没入链」最该避免的顺序。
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
		// 世界可能已经改了一半：记号留着，下次开机据它要求对账。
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
	// 记号先写成带条数的说法：中途被杀时，那个数字本身就是线索。
	if err := k.chain.Begin(cmd); err != nil {
		return out, err
	}
	stamp := k.clock.Now()
	record, err := k.chain.AppendAtomMeta(cmd, m.Call, group, 1, pairs, world.RecordMeta{
		Actor: string(m.Actor),
		Owner: m.Owner,
		Stamp: stamp.String(),
	})
	if err != nil {
		// 世界是后像、链上没记录：不撤记号，留给下次开机。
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
		// 链已经记下，基准却没跟上；链只追加，没有回滚点，只能如实报错。
		return out, fmt.Errorf("记录已入链，但基准存不下来：%w", err)
	}
	out.Time = at
	out.Seq = record.Seq
	out.Hash = record.Hash
	out.Stamp = record.Stamp
	return out, nil
}

// Digest 是文件内容的摘要，用作保存时的 base。
func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func (k *K) readMaybe(path string) ([]byte, bool, error) {
	content, err := k.world.ReadBytes(path)
	if err == nil {
		return content, true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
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

// applyLocked 是真正的写：调用方必须已经持锁。
func (k *K) applyLocked(m Meta, ops []world.Op) (Receipt, error) {
	group := m.Group
	if group == "" {
		group = world.NewGroup()
	}
	cmd := m.Cmd
	if cmd == "" {
		cmd = describe(ops)
	}
	// 先记账后改世界：记号落不下，就一个字节都不动。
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
	record, err := k.chain.AppendAtomMeta(cmd, m.Call, group, 1, pairs, world.RecordMeta{
		Actor: string(m.Actor),
		Owner: m.Owner,
		Stamp: stamp.String(),
	})
	if err != nil {
		return Receipt{}, k.abort(pairs, fmt.Errorf("改完了但入不了链：%w", err))
	}
	// 时钟要持久化，否则重启后可能倒退（跨设备比较会因此出错）。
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
	}, nil
}

// abort 按逆序回滚已经生效的指令。
//
// 回滚成功 → 世界是干净的，撤掉记号，返回原因。
// 回滚失败 → 世界已经脏了，**记号必须留着**：下次开机据此要求对账。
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

// locker 是跨进程写锁。实现在 lock_windows.go / lock_unix.go：
// 两个平台都靠操作系统的句柄语义在进程死亡时自动释放，不自己写租约。
type locker interface {
	acquire(timeout time.Duration) error
	release()
}

func (k *K) withLock(fn func() error) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := k.lock.acquire(lockTimeout); err != nil {
		return fmt.Errorf("等写锁：%w", err)
	}
	defer k.lock.release()
	return fn()
}

// describe 在没有命令原文时用指令本身拼一句，至少能看出改了什么。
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

// nodeID 读（或第一次生成）这个工程的节点标识。
//
// 它必须稳定：跨设备比较逻辑时钟时，节点名是打破并列的最后一级。
// 用随机数而不是主机名：同一台机器上两个工程、或换了主机名都不该变。
func nodeID(state string) (string, error) {
	path := filepath.Join(state, "node")
	data, err := os.ReadFile(path)
	if err == nil {
		if id := strings.TrimSpace(string(data)); id != "" {
			return id, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return "", err
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(id+"\n"), 0o600); err != nil {
		return "", err
	}
	return id, nil
}

func randomID() (string, error) {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}
