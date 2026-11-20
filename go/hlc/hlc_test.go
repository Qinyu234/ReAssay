package hlc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"
)

// newClockAt 造一个纯内存时钟，并把物理时间钉死在 ms。注入点就是 Clock.now
// 字段：测试可以在运行中替换它来模拟物理时钟倒退。
func newClockAt(t *testing.T, node string, ms int64) *Clock {
	t.Helper()
	c, err := New(node, "")
	if err != nil {
		t.Fatalf("New(%q, \"\") 失败: %v", node, err)
	}
	c.now = func() time.Time { return time.UnixMilli(ms) }
	return c
}

// mustGreater 断言 a > b（按 HLC 全序），失败时打印具体戳。
func mustGreater(t *testing.T, a, b Stamp, what string) {
	t.Helper()
	if Compare(a, b) <= 0 {
		t.Fatalf("%s: 期望 %v > %v，实际 Compare=%d", what, a, b, Compare(a, b))
	}
}

// 性质 1：同一进程连续 Now 严格递增（物理时钟完全不动）。
func TestNowMonotonic(t *testing.T) {
	const wall = int64(1_700_000_000_123)
	c := newClockAt(t, "node-a", wall)

	prev := c.Now()
	if prev.Wall != wall || prev.Counter != 0 || prev.Node != "node-a" {
		t.Fatalf("第一个戳 = %+v，期望 Wall=%d Counter=0 Node=node-a", prev, wall)
	}
	for i := 0; i < 1000; i++ {
		got := c.Now()
		if Compare(prev, got) >= 0 {
			t.Fatalf("第 %d 次 Now 没有严格递增: prev=%v now=%v", i+1, prev, got)
		}
		if got.Wall != wall {
			t.Fatalf("物理时间没动，Wall 却从 %d 变成 %d", wall, got.Wall)
		}
		if got.Counter != prev.Counter+1 {
			t.Fatalf("Counter 应逐次加一: prev=%d now=%d", prev.Counter, got.Counter)
		}
		prev = got
	}
	if prev.Counter != 1000 {
		t.Fatalf("1001 次 Now 后 Counter = %d，期望 1000", prev.Counter)
	}
	if c.Last() != prev {
		t.Fatalf("Last() = %v，期望等于最后一个戳 %v", c.Last(), prev)
	}
}

// 性质 2：物理时钟倒退时 Now 仍然严格递增，Wall 不回退。
func TestNowPhysicalClockBackward(t *testing.T) {
	c := newClockAt(t, "node-b", 5000)
	a := c.Now()

	c.now = func() time.Time { return time.UnixMilli(4000) }
	b := c.Now()

	c.now = func() time.Time { return time.UnixMilli(1) }
	d := c.Now()

	mustGreater(t, b, a, "物理时间从 5000 退到 4000 后")
	mustGreater(t, d, b, "物理时间从 4000 退到 1 后")
	for _, got := range []Stamp{b, d} {
		if got.Wall != 5000 {
			t.Fatalf("Wall 应该保持高水位 5000，实际 %d（%v）", got.Wall, got)
		}
	}
	if b.Counter != 1 || d.Counter != 2 {
		t.Fatalf("倒退期间 Counter 应继续累加，实际 b=%d d=%d", b.Counter, d.Counter)
	}
}

// 性质 3：收到未来（但在上界内）的戳，本地 Wall 跳过去，返回值 > remote。
func TestObserveFuture(t *testing.T) {
	const wall = int64(1_700_000_000_000)
	c := newClockAt(t, "node-local", wall)
	before := c.Now()

	// 领先本地物理时间 1 分钟，仍在默认的 5 分钟上界内。
	remote := Stamp{Wall: wall + 60_000, Counter: 7, Node: "node-remote"}
	got, err := c.Observe(remote)
	if err != nil {
		t.Fatalf("Observe 上界内的未来戳不应失败: %v", err)
	}

	if got.Wall != remote.Wall {
		t.Fatalf("Observe 未来戳后 Wall = %d，期望跳到 %d", got.Wall, remote.Wall)
	}
	if got.Counter != remote.Counter+1 {
		t.Fatalf("Counter = %d，期望 remote.Counter+1 = %d", got.Counter, remote.Counter+1)
	}
	if got.Node != "node-local" {
		t.Fatalf("Observe 产生的戳应属于本地节点，实际 Node=%q", got.Node)
	}
	mustGreater(t, got, remote, "Observe 未来戳的返回值")
	mustGreater(t, got, before, "Observe 未来戳相对本地上一戳")
	if c.Last() != got {
		t.Fatalf("Last() = %v，期望等于 Observe 返回值 %v", c.Last(), got)
	}
}

// 性质 4：收到远在过去（Wall 远小于本地）的戳，本地不回退，返回值 > 本地上一戳。
func TestObservePast(t *testing.T) {
	c := newClockAt(t, "node-local", 5000)
	before := c.Now()

	remote := Stamp{Wall: 1000, Counter: 99, Node: "node-remote"}
	got, err := c.Observe(remote)
	if err != nil {
		t.Fatalf("Observe 过去戳不应失败: %v", err)
	}

	if got.Wall != 5000 {
		t.Fatalf("Observe 过去戳后 Wall = %d，不应从 5000 回退", got.Wall)
	}
	if got.Counter != before.Counter+1 {
		t.Fatalf("Counter = %d，期望本地上一 Counter+1 = %d", got.Counter, before.Counter+1)
	}
	mustGreater(t, got, before, "Observe 过去戳的返回值")
	mustGreater(t, got, remote, "Observe 过去戳相对 remote")
}

// 性质 4.1：远端 Wall 刚好等于默认上界时接受；超过一毫秒就拒绝，且拒绝后
// 本地状态（Wall/Counter/Last）保持原样。
func TestObserveRemoteAheadBound(t *testing.T) {
	const wall = int64(1_700_000_000_000)
	limit := int64(DefaultMaxRemoteAhead / time.Millisecond)

	t.Run("刚好在上界内接受", func(t *testing.T) {
		c := newClockAt(t, "node-local", wall)
		remote := Stamp{Wall: wall + limit, Counter: 3, Node: "node-remote"}
		got, err := c.Observe(remote)
		if err != nil {
			t.Fatalf("刚好在上界上的戳不应失败: %v", err)
		}
		if got.Wall != remote.Wall || got.Counter != remote.Counter+1 {
			t.Fatalf("Observe = %v，期望 Wall=%d Counter=%d", got, remote.Wall, remote.Counter+1)
		}
	})

	t.Run("明显超前拒绝且不污染状态", func(t *testing.T) {
		c := newClockAt(t, "node-local", wall)
		before := c.Now()
		remote := Stamp{Wall: wall + limit + 60_000, Counter: 3, Node: "node-remote"}

		got, err := c.Observe(remote)
		if !errors.Is(err, ErrRemoteAhead) {
			t.Fatalf("Observe 超前戳的错误 = %v，期望 ErrRemoteAhead", err)
		}
		if got != (Stamp{}) {
			t.Fatalf("拒绝时应返回零值戳，实际 %v", got)
		}
		if c.Last() != before {
			t.Fatalf("拒绝后 Last() = %v，期望保持 %v", c.Last(), before)
		}

		// 下一次本地事件仍从原来的 Wall/Counter 前进，没有被 remote 拖走。
		after := c.Now()
		if after.Wall != before.Wall || after.Counter != before.Counter+1 {
			t.Fatalf("拒绝后的 Now = %v，期望 Wall=%d Counter=%d", after, before.Wall, before.Counter+1)
		}
		if Compare(after, remote) >= 0 {
			t.Fatalf("拒绝后本地戳 %v 不应追上被拒的 remote %v", after, remote)
		}
	})
}

// 性质 4.2：上界可配置，不是写死的 5 分钟。
func TestObserveRemoteAheadConfigurable(t *testing.T) {
	const wall = int64(1_700_000_000_000)

	newClock := func(t *testing.T) *Clock {
		t.Helper()
		c, err := NewWithOptions("node-local", "", Options{MaxRemoteAhead: time.Second})
		if err != nil {
			t.Fatalf("NewWithOptions 失败: %v", err)
		}
		c.now = func() time.Time { return time.UnixMilli(wall) }
		return c
	}

	if _, err := newClock(t).Observe(Stamp{Wall: wall + 1000, Counter: 1, Node: "r"}); err != nil {
		t.Fatalf("配置上界内（1000ms）的戳不应失败: %v", err)
	}
	if _, err := newClock(t).Observe(Stamp{Wall: wall + 1001, Counter: 1, Node: "r"}); !errors.Is(err, ErrRemoteAhead) {
		t.Fatalf("超过配置上界（1001ms）的错误 = %v，期望 ErrRemoteAhead", err)
	}

	// 负数关闭上界：刻意的逃生口，行为要和文档一致。
	c, err := NewWithOptions("node-local", "", Options{MaxRemoteAhead: -1})
	if err != nil {
		t.Fatalf("NewWithOptions 失败: %v", err)
	}
	c.now = func() time.Time { return time.UnixMilli(wall) }
	if _, err := c.Observe(Stamp{Wall: wall + 24*60*60*1000, Counter: 1, Node: "r"}); err != nil {
		t.Fatalf("负数上界应关闭检查: %v", err)
	}
}

// 性质 5：Save 后新建 Clock 指向同一文件，Now 必须大于重启前最后一戳（即使
// 物理时钟倒退）。
func TestRestartFromDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hlc.json")

	c1, err := New("node-a", path)
	if err != nil {
		t.Fatalf("首次 New 失败: %v", err)
	}
	c1.now = func() time.Time { return time.UnixMilli(7000) }
	before := c1.Now()
	if err := c1.Save(); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	c2, err := New("node-a", path)
	if err != nil {
		t.Fatalf("重启 New 失败: %v", err)
	}
	if got := c2.Last(); got != before {
		t.Fatalf("重启后 Last() = %v，期望 %v", got, before)
	}
	// 模拟重启后物理时钟反而倒退。
	c2.now = func() time.Time { return time.UnixMilli(1) }
	after := c2.Now()
	mustGreater(t, after, before, "重启后的第一个 Now")
	if after.Wall != before.Wall || after.Counter != before.Counter+1 {
		t.Fatalf("重启后第一个戳 = %v，期望 Wall=%d Counter=%d", after, before.Wall, before.Counter+1)
	}

	// 原子写不应留下临时文件。
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读目录失败: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "hlc.json" {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("目录里应只有 hlc.json，实际 %v", names)
	}
}

// New 遇到不存在的文件应得到空状态，而不是报错，也不应创建文件。
func TestNewMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.json")
	c, err := New("node-x", path)
	if err != nil {
		t.Fatalf("New 不存在的文件不应报错: %v", err)
	}
	if got := c.Last(); got != (Stamp{}) {
		t.Fatalf("空时钟 Last() = %v，期望零值", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("New 不应创建状态文件，Stat 返回 %v", err)
	}
}

// 性质 6：Compare 全序——反对称、传递，且同 (Wall, Counter) 不同 Node 有确定顺序。
func TestCompareTotalOrder(t *testing.T) {
	stamps := []Stamp{
		{Wall: 0, Counter: 0, Node: ""},
		{Wall: 0, Counter: 0, Node: "a"},
		{Wall: 0, Counter: 0, Node: "b"},
		{Wall: 0, Counter: 1, Node: "a"},
		{Wall: 1, Counter: 0, Node: "a"},
		{Wall: 1, Counter: 0, Node: "b"},
		{Wall: 1, Counter: 7, Node: "a"},
		{Wall: 9, Counter: 0, Node: "a"},
		{Wall: -1, Counter: 99, Node: "z"},
	}

	// 反对称 + 自反。
	for i := range stamps {
		for j := range stamps {
			a, b := stamps[i], stamps[j]
			if got, want := Compare(a, b), -Compare(b, a); got != want {
				t.Fatalf("反对称失败: Compare(%v,%v)=%d，-Compare(%v,%v)=%d", a, b, got, b, a, want)
			}
			if i == j && Compare(a, b) != 0 {
				t.Fatalf("Compare(%v,%v) 应为 0，实际 %d", a, b, Compare(a, b))
			}
		}
	}

	// 传递性：a < b 且 b < c 必须推出 a < c。
	for i := range stamps {
		for j := range stamps {
			for k := range stamps {
				a, b, c := stamps[i], stamps[j], stamps[k]
				if Compare(a, b) < 0 && Compare(b, c) < 0 && Compare(a, c) >= 0 {
					t.Fatalf("传递性失败: %v < %v < %v，但 Compare(a,c)=%d", a, b, c, Compare(a, c))
				}
			}
		}
	}

	// 同 (Wall, Counter) 时 Node 决定顺序，且与字符串比较一致。
	a := Stamp{Wall: 1, Counter: 1, Node: "alpha"}
	b := Stamp{Wall: 1, Counter: 1, Node: "beta"}
	if Compare(a, b) >= 0 || Compare(b, a) <= 0 {
		t.Fatalf("同 (Wall,Counter) 应按 Node 排序: Compare(alpha,beta)=%d", Compare(a, b))
	}
	if a.String() >= b.String() {
		t.Fatalf("Node 的字符串顺序也应一致: %q >= %q", a.String(), b.String())
	}

	// 排序后严格递增（列表本身无重复）。
	sorted := append([]Stamp(nil), stamps...)
	sort.Slice(sorted, func(i, j int) bool { return Compare(sorted[i], sorted[j]) < 0 })
	for i := 1; i < len(sorted); i++ {
		if Compare(sorted[i-1], sorted[i]) >= 0 {
			t.Fatalf("排序后第 %d/%d 项不严格递增: %v >= %v", i-1, i, sorted[i-1], sorted[i])
		}
	}
}

// 性质 7：16 个 goroutine 各取 500 个戳，全部互不相同，排序后严格递增。
func TestConcurrentNowUnique(t *testing.T) {
	const (
		goroutines   = 16
		perGoroutine = 500
		total        = goroutines * perGoroutine
	)
	c, err := New("node-c", "")
	if err != nil {
		t.Fatalf("New 失败: %v", err)
	}
	// 钉死物理时间，逼所有并发都走 Counter 递增路径，最容易暴露竞态。
	c.now = func() time.Time { return time.UnixMilli(1_700_000_000_000) }

	stamps := make(chan Stamp, total)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perGoroutine; i++ {
				stamps <- c.Now()
			}
		}()
	}
	close(start)
	wg.Wait()
	close(stamps)

	all := make([]Stamp, 0, total)
	seen := make(map[Stamp]struct{}, total)
	for s := range stamps {
		if _, dup := seen[s]; dup {
			t.Fatalf("出现重复戳: %v", s)
		}
		seen[s] = struct{}{}
		all = append(all, s)
	}
	if len(all) != total {
		t.Fatalf("收到 %d 个戳，期望 %d", len(all), total)
	}

	sort.Slice(all, func(i, j int) bool { return Compare(all[i], all[j]) < 0 })
	for i := 1; i < len(all); i++ {
		if Compare(all[i-1], all[i]) >= 0 {
			t.Fatalf("并发排序后第 %d/%d 项不严格递增: %v >= %v", i-1, i, all[i-1], all[i])
		}
	}
	if all[0].Counter != 0 || all[len(all)-1].Counter != total-1 {
		t.Fatalf("Counter 范围 = [%d,%d]，期望 [0,%d]", all[0].Counter, all[len(all)-1].Counter, total-1)
	}
}

// 解码：String -> ParseStamp 必须回到原值（含零值、空节点、带连字符/非 ASCII 的节点）。
func TestParseStampRoundTrip(t *testing.T) {
	cases := []Stamp{
		{},
		{Wall: 1_700_000_000_000, Counter: 0, Node: "n1"},
		{Wall: 1_700_000_000_000, Counter: 42, Node: "node-with-dash"},
		{Wall: 1, Counter: maxCounter, Node: "节点"},
		{Wall: 9999999999999, Counter: 0, Node: ""},
	}
	for _, want := range cases {
		encoded := want.String()
		got, err := ParseStamp(encoded)
		if err != nil {
			t.Fatalf("ParseStamp(%q) 失败: %v", encoded, err)
		}
		if got != want {
			t.Fatalf("往返不一致: %+v -> %q -> %+v", want, encoded, got)
		}
	}

	bad := []string{
		"",
		"abc",
		"0000000000000_00000000-n",
		"0000000000000-0000000-n",    // 计数器少一位
		"0000000000000-000000000-n",  // 计数器多一位
		"00000000000000-00000000-n",  // Wall 多一位
		"-000000000001-00000000-n",   // 负 Wall：定长编码不保序
		"0000000000000-0000000a-n",   // 非十进制计数器
		"0000000000000-9999999999-n", // 10 位但超出 uint32
	}
	for _, s := range bad {
		if got, err := ParseStamp(s); err == nil {
			t.Errorf("ParseStamp(%q) 应报错，实际得到 %+v", s, got)
		}
	}
}

// 性质 8：1000 个戳按字符串排序与按 Compare 排序结果一致。
func TestStringOrderMatchesCompare(t *testing.T) {
	const n = 1000
	stamps := make([]Stamp, 0, n)
	for i := 0; i < n; i++ {
		stamps = append(stamps, Stamp{
			Wall:    int64(1_700_000_000_000 + (i*37)%97),
			Counter: uint32((i * 131) % 10_000),
			Node:    fmt.Sprintf("node-%02d", i%13),
		})
	}

	byCompare := append([]Stamp(nil), stamps...)
	sort.Slice(byCompare, func(i, j int) bool { return Compare(byCompare[i], byCompare[j]) < 0 })

	byString := append([]Stamp(nil), stamps...)
	sort.Slice(byString, func(i, j int) bool { return byString[i].String() < byString[j].String() })

	for i := range byCompare {
		if byCompare[i] != byString[i] {
			t.Fatalf("第 %d 项排序结果不同: Compare 序=%v，字符串序=%v", i, byCompare[i], byString[i])
		}
	}

	// 再单独验证「字符串排序 + ParseStamp」得到的逻辑序不下降。
	encoded := make([]string, 0, n)
	for _, s := range stamps {
		encoded = append(encoded, s.String())
	}
	sort.Strings(encoded)

	var prev Stamp
	for i, s := range encoded {
		got, err := ParseStamp(s)
		if err != nil {
			t.Fatalf("解析排序后的第 %d 个字符串 %q 失败: %v", i, s, err)
		}
		if i > 0 && Compare(prev, got) > 0 {
			t.Fatalf("字符串序与逻辑序冲突: %v > %v（原文 %q）", prev, got, s)
		}
		prev = got
	}
}

// 计数器到 uint32 上限时借位到 Wall，保证编码宽度不变且顺序仍然正确。
func TestCounterOverflowRollsIntoWall(t *testing.T) {
	c := newClockAt(t, "node-overflow", 1000)
	c.mu.Lock()
	c.wall = 1000
	c.counter = maxCounter
	c.started = true
	c.mu.Unlock()

	got := c.Now()
	if got.Wall != 1001 || got.Counter != 0 {
		t.Fatalf("计数器溢出后 = %v，期望 Wall=1001 Counter=0", got)
	}
	if len(got.String()) != wallDigits+1+counterDigits+1+len(got.Node) {
		t.Fatalf("溢出后编码宽度被破坏: %q", got.String())
	}
}
