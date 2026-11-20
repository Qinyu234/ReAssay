// Package hlc 实现 Kulkarni et al. 的混合逻辑时钟（Hybrid Logical Clock）。
//
// 这个项目里读、写、撤销都要落在同一条因果线上：写有哈希链的 seq，读却没有。
// HLC 用「物理毫秒 + 同毫秒内计数 + 节点标识」给出一个单调、可比、能跨进程
// 持久化的戳，正好补上读事件的位置。Wall 只是物理时间的高水位，不是真实时钟；
// 它一旦被推高就绝不回退。
//
// 编码格式为 "%013d-%010d-%s"（13 位毫秒、10 位计数器、节点）。定长补零是为了
// 让字符串的字典序与 Compare 的逻辑序完全一致，从而可以直接按 TEXT 存进
// SQLite / PostgreSQL，或者按字符串排 JSON 数组。
package hlc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// 编码宽度。Wall 用 13 位十进制，到 2286 年都够；Counter 用 10 位十进制，
// 正好装下 uint32 的上限 4294967295。Counter 涨到上限时 Clock 会把它进位到
// Wall，保证本包产生的戳始终能按定长编码，且编码后的顺序仍然正确。
const (
	wallDigits    = 13
	counterDigits = 10
	maxCounter    = 4_294_967_295

	// DefaultMaxRemoteAhead 是 Observe 允许远端 Wall 领先本地物理时间的默认
	// 上界。它只是默认值；具体上界由 Options.MaxRemoteAhead 配置。
	DefaultMaxRemoteAhead = 5 * time.Minute
)

// Stamp 是一个混合逻辑戳。零值可用，表示「还没发生过任何事件」。
type Stamp struct {
	Wall    int64  // 毫秒
	Counter uint32 // 同一毫秒内的序号
	Node    string // 产生它的节点标识，用来打破纯并列
}

// Compare 是全序：先 Wall，再 Counter，最后 Node。返回 -1/0/1。
//
// Node 必须参与比较：两个不同节点可能在同一毫秒产生相同 Counter，只有节点
// 标识能把它们排成确定顺序，否则跨进程去重和排序就没有唯一答案。
func Compare(a, b Stamp) int {
	switch {
	case a.Wall < b.Wall:
		return -1
	case a.Wall > b.Wall:
		return 1
	case a.Counter < b.Counter:
		return -1
	case a.Counter > b.Counter:
		return 1
	case a.Node < b.Node:
		return -1
	case a.Node > b.Node:
		return 1
	default:
		return 0
	}
}

// String 返回定长编码。只有 Wall 在 [0, 10^13)、Counter 不超过 10 位十进制时，
// 字典序才与 Compare 一致。本包的 Clock 产生的 Counter 不超过 uint32；Wall 默认
// 来自物理毫秒或上界内的远端戳，所以在 2286 年之前成立。把 MaxRemoteAhead 设为
// 负数时，调用方要自己保证 Wall 不超过 13 位。
func (s Stamp) String() string {
	return fmt.Sprintf("%013d-%010d-%s", s.Wall, s.Counter, s.Node)
}

// ParseStamp 解析 String 的输出。负 Wall 会被拒绝：负数的补零字符串不满足
// 字典序等于数值序（例如 -2 的字符串反而大于 -1），放进来会破坏 SQL 排序。
func ParseStamp(s string) (Stamp, error) {
	// 前缀 = Wall + "-" + Counter + "-"，节点可以为空（零值 Stamp 的节点就是空）。
	const prefixLen = wallDigits + 1 + counterDigits + 1
	if len(s) < prefixLen {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 太短，至少需要 %d 字节", s, prefixLen)
	}
	counterStart := wallDigits + 1
	counterEnd := counterStart + counterDigits
	if s[wallDigits] != '-' || s[counterEnd] != '-' {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 不是 %%013d-%%010d-节点 格式", s)
	}

	wall, err := strconv.ParseInt(s[:wallDigits], 10, 64)
	if err != nil {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 的 Wall 非法: %w", s, err)
	}
	if wall < 0 {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 的 Wall 为负，定长编码不支持", s)
	}
	counter, err := strconv.ParseUint(s[counterStart:counterEnd], 10, 32)
	if err != nil {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 的 Counter 非法: %w", s, err)
	}
	return Stamp{Wall: wall, Counter: uint32(counter), Node: s[counterEnd+1:]}, nil
}

// Options 配置 Clock 的策略。零值使用默认值。
type Options struct {
	// MaxRemoteAhead 是 Observe 允许远端 Wall 领先本地物理时间的上界。
	// 零值用 DefaultMaxRemoteAhead（5 分钟）；负数表示不设上界。
	MaxRemoteAhead time.Duration
}

// ErrRemoteAhead 表示被观察的远端戳超前本地物理时间太多，已拒绝。
var ErrRemoteAhead = errors.New("hlc: remote wall is too far ahead of local physical time")

// Clock 是本地时钟状态。零值不可用，必须经 New 构造。
type Clock struct {
	mu      sync.Mutex
	node    string
	path    string
	wall    int64
	counter uint32
	started bool // 是否已经产生过事件；没产生过时 Last 返回零值 Stamp
	now     func() time.Time

	// maxRemoteAhead 是 Observe 的上界，单位毫秒；负数表示不设上界。
	maxRemoteAhead int64
}

// diskState 是落盘格式。字段少而稳定，便于以后跨语言读取。
type diskState struct {
	Wall    int64  `json:"wall"`
	Counter uint32 `json:"counter"`
	Node    string `json:"node"`
}

// New 造一个使用默认 Options 的时钟。等价于 NewWithOptions(node, path, Options{})。
//
// path 为空表示纯内存时钟，此时 Save 会返回错误。文件不存在或为空都按空
// 状态处理——首次启动不该因为还没有状态文件而失败。文件存在但内容损坏则
// 报错，不能悄悄把时钟重置到零，那会破坏重启后的单调性。
func New(node, path string) (*Clock, error) {
	return NewWithOptions(node, path, Options{})
}

// NewWithOptions 造一个时钟，并按 opts 配置策略。
func NewWithOptions(node, path string, opts Options) (*Clock, error) {
	if node == "" {
		return nil, errors.New("hlc: node 不能为空")
	}
	maxRemoteAhead := int64(DefaultMaxRemoteAhead / time.Millisecond)
	switch {
	case opts.MaxRemoteAhead > 0:
		maxRemoteAhead = opts.MaxRemoteAhead.Milliseconds()
	case opts.MaxRemoteAhead < 0:
		maxRemoteAhead = -1
	}
	c := &Clock{node: node, path: path, now: time.Now, maxRemoteAhead: maxRemoteAhead}
	if path == "" {
		return c, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c, nil
		}
		return nil, fmt.Errorf("hlc: 读取状态 %s: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return c, nil
	}

	var st diskState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("hlc: 解析状态 %s: %w", path, err)
	}
	c.wall = st.Wall
	c.counter = st.Counter
	// 文件里的 Node 只用于排查；时钟身份以 New 的参数为准。
	c.started = st.Wall != 0 || st.Counter != 0
	return c, nil
}

// Now 为本地事件取一个新戳：Wall 取 max(物理时间, 上一个 Wall)，必要时 Counter++。
func (c *Clock) Now() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()

	pt := c.now().UnixMilli()
	var next uint64
	if pt > c.wall {
		// 物理时间前进：Wall 跟进，Counter 归零。归零是安全的，因为 Wall
		// 已经严格大于上一戳。
		c.wall = pt
		next = 0
	} else {
		// 物理时间不动或倒退：Wall 保持高水位，靠 Counter 保证严格递增。
		// 这就是物理时钟倒退时仍然单调的原因。
		next = uint64(c.counter) + 1
	}
	return c.advanceLocked(c.wall, next)
}

// Observe 收到别的节点的戳：按 HLC 规则推进本地状态，返回由此产生的新戳。
//
// 规则可以拆成三种情况（newWall = max(本地 Wall, remote.Wall, 本地物理时间)）：
//  1. newWall 等于本地和 remote 的 Wall：Counter 取两者较大值再加一；
//  2. newWall 只等于本地 Wall：说明 remote 在过去，Counter 本地加一；
//  3. newWall 只等于 remote.Wall：跳到 remote 的 Wall，Counter 取 remote 加一；
//     若 newWall 只等于本地物理时间（比两者都新），Counter 归零。
//
// 必须把本地物理时间也放进 max：否则本地刚发生过、但还没打戳的物理事件
// 会拿到一个比真实时间更旧的 Wall，之后 SameWall 的分支还会错误地复用旧
// Counter。把物理时间算进来，Observe 返回的戳就一定不落后于本机现在。
//
// 如果 remote.Wall 比本地物理时间超前超过 maxRemoteAhead（默认 5 分钟），
// 返回 ErrRemoteAhead 且不推进本地状态：HLC 不会自己回来，接受一个坏节点
// 等于把整条时间线拖到未来。
func (c *Clock) Observe(remote Stamp) (Stamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	pt := c.now().UnixMilli()
	if c.maxRemoteAhead >= 0 && remote.Wall > pt {
		if ahead := remote.Wall - pt; ahead > c.maxRemoteAhead {
			return Stamp{}, fmt.Errorf("%w: remote wall %d is %dms ahead of local physical time %d, limit %dms",
				ErrRemoteAhead, remote.Wall, ahead, pt, c.maxRemoteAhead)
		}
	}

	newWall := c.wall
	if remote.Wall > newWall {
		newWall = remote.Wall
	}
	if pt > newWall {
		newWall = pt
	}

	var next uint64
	switch {
	case newWall == c.wall && newWall == remote.Wall:
		// 同一毫秒：取较大的 Counter 再加一，保证结果严格大于双方。
		next = uint64(max(c.counter, remote.Counter)) + 1
	case newWall == c.wall:
		// remote 在过去：本地不回退，只把 Counter 往前推。
		next = uint64(c.counter) + 1
	case newWall == remote.Wall:
		// remote 在未来（或与本机物理时间并列）：追上它的 Wall。
		next = uint64(remote.Counter) + 1
	default:
		// 本地物理时间比双方都新：Wall 跳到物理时间，Counter 从零开始。
		next = 0
	}
	return c.advanceLocked(newWall, next), nil
}

// Save 把当前状态写盘（原子替换）。Load 状态在 New 里完成。
func (c *Clock) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.path == "" {
		return errors.New("hlc: 未配置持久化路径")
	}
	// 在锁内取快照，保证写出去的是某一个一致时刻的状态，而不是写一半又被
	// Now 改掉。
	data, err := json.Marshal(diskState{
		Wall:    c.wall,
		Counter: c.counter,
		Node:    c.node,
	})
	if err != nil {
		return fmt.Errorf("hlc: 编码状态: %w", err)
	}
	data = append(data, '\n')
	if err := writeFileAtomic(c.path, data); err != nil {
		return fmt.Errorf("hlc: 保存状态 %s: %w", c.path, err)
	}
	return nil
}

// Last 是当前状态（不推进）。从未产生过事件时返回零值 Stamp。
func (c *Clock) Last() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return Stamp{}
	}
	return Stamp{Wall: c.wall, Counter: c.counter, Node: c.node}
}

// advanceLocked 把状态推进到 (wall, counter) 并返回新戳。counter 用 uint64
// 传入，是为了在 remote.Counter == MaxUint32 或本地计数器到顶时先判断进位，
// 而不是让 uint32 静默回绕。
func (c *Clock) advanceLocked(wall int64, counter uint64) Stamp {
	if counter > maxCounter {
		// 10 位十进制装不下（uint32 到顶）：借一位到 Wall。新 Wall 一定严格
		// 大于旧 Wall，也严格大于被观察的 remote.Wall，所以单调性和全序都保住了。
		wall++
		counter = 0
	}
	c.wall = wall
	c.counter = uint32(counter)
	c.started = true
	return Stamp{Wall: c.wall, Counter: c.counter, Node: c.node}
}

// writeFileAtomic 先写同目录临时文件、fsync，再 rename 覆盖目标。
//
// 同目录是必须的：跨文件系统的 rename 不原子，甚至可能直接失败。先 fsync
// 再改名，避免断电后留下一个「名字对、内容空」的状态文件。Windows 上
// os.Rename 会替换已存在的目标（MoveFileEx + REPLACE_EXISTING）。
func writeFileAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmpName, path); err != nil {
		return err
	}

	// 目录项也刷一次，保证 rename 本身落盘。Windows 上打开目录可能失败，
	// 这属于尽力而为，不影响已经成功的文件替换。
	if d, derr := os.Open(dir); derr == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
