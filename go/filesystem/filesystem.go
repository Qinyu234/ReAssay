// Package filesystem 是模型路径的 FS 调度器：拆原子、定顺序、记账；当前仍直接写
// 世界与链，M1 待迁入 go/kernel 门。
//
// 模型的一步工具调用不是函数调用，而是一条事件：agent 侧解析完厂商的回应，
// 把 {id, script} 交给这里；这里拆成原子指令、按顺序落到盘上，再回一条结果。
// 世界与链由这里直接写；kernel 是另一条写入口，M1 待合并。
//
// 理想顺序与时间：命令在触发的瞬间生效，延迟为零，顺序就是提交顺序。
//
// 实际顺序照现代并发模型里最常用的一条：
//
//   - 写原子（改世界的、外部程序）按**票号**全序执行：先提交的先落盘。
//     链的顺序因此等于提交顺序，撤销才有一个确定的尾巴。cd 只改会话视角
//     （δ(cd)=∅），走读锁，不占票号、也不留 pending。
//   - 读原子之间并行（读锁）。只读原子可交换：它不产生指令对、不改世界，
//     两个读同时执行与先后执行输出相同。
//   - 读与写**不**可交换，所以一次调用开始先过一道屏障：等它之前提交的写
//     全部落地。读只保证看得见自己的写和更早的写，不保证看得见之后的写。
//   - 拒绝优先：解析不出、路径非法、前置条件不满足，就在那一段停下并报错，
//     不猜、也不降级成真 shell。已经落地的原子留在链里，撤销照常。
//
// 读不改世界，所以不进链、也不能撤销；但它对读方是可见的。读的凭据
// （路径、当时的整文件摘要、返回的行数）只记在会话侧（Reply.Reads），
// 供上下文服务回答「模型看过哪一版」。读记录是观察，不是前置条件：
// 推断或摘要失败就丢掉那一条，命令结果不受影响。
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

// maxAtoms 是一次调用最多拆出多少段。防止一串命令把链刷满。
const maxAtoms = 64

// Atom 是一条原子指令执行完的样子。它进会话日志：模型看得见这一段做了什么。
type Atom struct {
	Stage   int      `json:"stage"`
	Cmd     string   `json:"cmd"`
	Seq     int64    `json:"seq,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Exit    int      `json:"exit"`
	Skipped bool     `json:"skipped,omitempty"`
	Err     string   `json:"err,omitempty"`
}

// Reply 是一次工具调用的事件结果。
type Reply struct {
	// Group 是这次调用的分组号：链里每个原子都带着它。
	Group  string
	Output string
	Exit   int
	Err    error
	Atoms  []Atom
	// Cwd 是执行完的视角，永远是虚拟绝对路径（/<注册名>/<项目名>/…）。
	// 视角属于这一次调用：每次 Run 都从挂载点开始，cd 不带到下一次
	// （真 bash 工具也是这样）。
	Cwd     string
	Seq     int64    // 最后一个写进链的序号
	Changed []string // 这次调用动过的路径
	// Reads 是这次调用真的读到的路径凭据，按执行顺序。它不进链：
	// 读不改世界，也就不占链号、不可撤销。
	Reads []Read
	Wall  time.Duration
}

// Manager 是 FS manager。
type Manager struct {
	world *world.World
	chain *world.Chain
	// mount 是这次会话的虚拟挂载点：初始 cwd 是 /<注册名>/<项目名>。
	// 它是必需的，没有零值退路：New 拒绝无效挂载点。
	mount bash.Mount

	rw sync.RWMutex // 世界：读共享，写独占

	// Clock 给链记录带逻辑戳与 actor。为 nil 时记录不带归因——只有测试会这
	// 样构造；生产路径（cmd/msg、cases）必须给它，否则 I6 在这条路上不成立。
	Clock *hlc.Clock

	mu   sync.Mutex
	cond *sync.Cond
	// 写票号：判断谁先落地。submitted/applied 是读屏障的依据。
	next      uint64
	serving   uint64
	submitted uint64
	applied   uint64
}

// New 把世界、链和挂载点交给管理器。三者都必须给出：不记账的执行没有
// 意义，不挂载的坐标系则会泄漏宿主路径。
//
// mount 必需且必须能在虚拟空间里表达（owner/project 都是合法路径段）。
// 不合格就拒绝启动：静默退回「cwd 空串＝世界根」的旧语义，等于把宿主绝对
// 路径重新暴露给 agent，这比启动失败糟得多。
//
// 打开时先把整条链验一遍：哈希不连续、被改写、或者是不带哈希的老记录，
// 都在这里拒绝。宁可打不开，也不要在一个来路不明的链上继续记账——
// 往上追加只会把假的变成"看起来更真的"。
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

// Run 执行一段脚本：解析 → 拆成原子 → 按票号/读锁执行 → 记账。
// call 是模型这次工具调用的 id，原样写进链记录。
func (m *Manager) Run(ctx context.Context, script, call string) Reply {
	start := time.Now()
	reply := Reply{}
	fail := func(err error, code int) Reply {
		// 链/世界错误可能带宿主绝对路径；Reply 是给 agent 看的。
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

	// 读屏障：先让我之前提交的写全部落地，再谈执行顺序。
	m.barrier()
	reply.Group = world.NewGroup()

	// 视角是调用级的：每次从挂载点开始，cd 只活在这条脚本里。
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
		// 错误进 Reply/Atom 之前先去掉宿主路径：模型的可见面只有虚拟坐标。
		result.err = bash.HideHostRootWorld(m.world, result.err)
		info.Exit, info.Seq, info.Changed = result.exit, result.seq, result.changed
		if result.err != nil {
			info.Err = result.err.Error()
		}
		reply.Atoms = append(reply.Atoms, info)
		reply.Seq = info.Seq
		reply.Changed = append(reply.Changed, info.Changed...)
		reply.Reads = append(reply.Reads, result.reads...)
		// bash 的退出码是**最后执行的那一段**的；`a ; b` 里 a 失败但 b 成功，就是 0。
		// 错误也照这条：`! ( cat missing )` 最终成功，就不该把失败粘在回复上。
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

// runAtom 执行一个原子。写走票号 + 写锁，读只拿读锁。
func (m *Manager) runAtom(ctx context.Context, atom bash.Atom, call, group string, stage int, cwd string) atomResult {
	if !atom.Write() {
		m.rw.RLock()
		text, exit, pairs, next, err := bash.Run(ctx, m.world, atom, cwd, m.mount)
		// 读记录和这次执行看的是同一份世界：锁没放，摘要就是读的那一刻。
		// 失败的命令不记：它没把字节交回给模型（部分读到也会被整段丢弃），
		// 记了反而会把「没看到」说成「看到了」。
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
		// 留不下记号就不动世界：宁可拒绝这次写，也不留一个查不出的改动。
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
	// 入链成功，或一个字节都没动 → 世界是干净的，撤掉记号。
	// 改了却没入链 → 记号留着，下次开机报出来。
	//
	// 外部程序的护栏判「状态被碰过」时尤其要留：那种情况下世界已经脏了、
	// 链上却没有记录，正是记号存在的意义。撤掉它等于替攻击者善后。
	if err == nil || (len(pairs) == 0 && !errors.Is(err, bash.ErrWorldMayBeDirty)) {
		m.chain.End()
	}
	m.rw.Unlock()
	m.finishWrite()
	return atomResult{text: text, exit: exit, seq: seq, changed: changed, cwd: next, err: err}
}

// appendRecord 把一组指令对写进链。
//
// 有时钟就带 actor 与逻辑戳：模型通过 bash 改的东西也要能回答「谁改的、什么
// 时候改的」。归因不能只存在于 kernel 那条路上——那条路现在只接了 host。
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
	// 时钟要持久化，否则重启后可能倒退（跨设备比较会因此出错）。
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

// waitWrite 等到轮到自己。票号是抢的，落地顺序是定的。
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

// barrier 等「到此刻为止提交的写」全部落地。
func (m *Manager) barrier() {
	m.mu.Lock()
	want := m.submitted
	for m.applied < want {
		m.cond.Wait()
	}
	m.mu.Unlock()
}

// shouldSkip 是 && / || 的跳过规则。被跳过的段不改变上一次的结果。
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
