package world

// mutation_gap_test.go 补齐 .tmp/mutation/report.md 里暴露的测试缺口：
//   - append（fs.redirect_append）在 p 不可读/不存在时必须拒绝（SEMANTICS 4.2）；
//   - reservedName 的 COM/LPT 编号边界与大小写/扩展名；
//   - checkRegular 不能把 Lstat 的错误吞成 nil；
//   - HLC 计数器在 uint32 上限附近的进位（经公开 API 构造状态）。
//
// 这些用例都只观察既有语义，不修改生产代码。

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"reassay/hlc"
)

// append 的前置条件是 p 可读：不存在的文件不能被当成空文件追加。
// 同时断言失败后世界没有长出文件（S01/S02/S03）。
func TestRedirectAppendRequiresReadablePreImage(t *testing.T) {
	w := tempWorld(t)
	op := Op{Kind: KindRedirectAppend, Path: "missing.txt", Content: []byte("x\n")}

	if err := op.Apply(w); err == nil {
		t.Fatal("对不存在的文件 append 成功了；SEMANTICS 4.2 要求 p 可读，不存在则拒绝")
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("append 不存在的文件 err = %v，期望 fs.ErrNotExist", err)
	}
	if _, err := op.Inverse(w); err == nil {
		t.Fatal("对不存在的文件求 append 的逆元成功了，期望拒绝")
	}
	// 失败路径不能留下副作用。
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("失败的 append 在世界里留下了文件: %v", files)
	}
	if _, err := os.Lstat(filepath.Join(w.Root(), "missing.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("失败的 append 在磁盘上留下了文件: %v", err)
	}
}

// 空文件是合法的追加目标：先写空文件，再 append，最后逆元必须还原成空文件。
func TestRedirectAppendOntoEmptyFile(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("empty.txt", nil); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindRedirectAppend, Path: "empty.txt", Content: []byte("first\n")}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply: %v", err)
	}
	got, err := w.ReadBytes("empty.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "first\n" {
		t.Fatalf("append 到空文件后 = %q，期望 %q", got, "first\n")
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	got, err = w.ReadBytes("empty.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("撤销 append 后 = %q，期望空文件", got)
	}
}

// reservedName 的边界：COM1..COM9/LPT1..LPT9、带扩展名、大小写都必须拒绝；
// COM10/LPT10 以及 COM0 不在 Win32 保留名清单里，不能被误判（S07/S08）。
func TestReservedDeviceNameBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		reserved bool
	}{
		{"CON", true},
		{"con", true},
		{"CoN", true},
		{"CON.txt", true},
		{"con.log", true},
		{"NUL", true},
		{"PRN", true},
		{"AUX", true},
		{"CONIN$", true},
		{"CONOUT$", true},
		{"COM1", true},
		{"COM9", true},
		{"com5", true},
		{"CoM3", true},
		{"LPT1", true},
		{"LPT9", true},
		{"lpt7", true},
		{"LpT9.txt", true},
		{"COM1.txt", true},
		{"lpt1.log", true},

		{"COM10", false},
		{"LPT10", false},
		{"com10", false},
		{"lpt10.txt", false},
		{"COM0", false},
		{"LPT0", false},
		{"COM", false},
		{"LPT", false},
		{"CONSOLE", false},
		{"COM1x", false},
		{"LPT9x", false},
		{"MYCON", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := reservedName(tc.name); got != tc.reserved {
				t.Fatalf("reservedName(%q) = %v，期望 %v", tc.name, got, tc.reserved)
			}
			// 合法段与保留名互为反面：这些名字不含其它非法字符。
			if got := validSegment(tc.name); got == tc.reserved {
				t.Fatalf("validSegment(%q) = %v，与 reservedName=%v 冲突", tc.name, got, tc.reserved)
			}
		})
	}

	// 端到端：保留名被写入拒绝；COM10/LPT10 是普通文件名。
	w := tempWorld(t)
	for _, name := range []string{"COM1", "lpt9.txt", "CON.txt"} {
		if err := w.WriteBytes(name, []byte("pwn")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v，期望 ErrInvalidPath", name, err)
		}
	}
	for _, name := range []string{"COM10", "LPT10"} {
		if err := w.WriteBytes(name, []byte("ok")); err != nil {
			t.Errorf("WriteBytes(%q) = %v，期望成功", name, err)
		}
	}
}

// checkRegular 直接对 Lstat 失败负责：不存在/不可访问的路径必须把错误交出来，
// 不能被当成“普通文件”放行（S09）。
func TestCheckRegularDoesNotSwallowLstatError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	err := checkRegular(missing)
	if err == nil {
		t.Fatal("checkRegular(不存在的路径) = nil，Lstat 的错误被吞掉了")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("checkRegular(不存在的路径) = %v，期望 fs.ErrNotExist", err)
	}
}

// 非普通文件同样拒绝：目录、符号链接都不能通过 checkRegular。
func TestCheckRegularRejectsNonRegular(t *testing.T) {
	dir := t.TempDir()
	if err := checkRegular(dir); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("checkRegular(目录) = %v，期望 ErrNotRegular", err)
	}

	regular := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(regular, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkRegular(regular); err != nil {
		t.Fatalf("checkRegular(普通文件) = %v，期望 nil", err)
	}

	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(regular, link); err != nil {
		// Windows 未开启开发者模式/管理员时可能拿不到创建符号链接的权限。
		t.Skipf("无法创建符号链接，跳过链接用例: %v", err)
	}
	if err := checkRegular(link); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("checkRegular(符号链接) = %v，期望 ErrNotRegular", err)
	}
}

// HLC 计数器边界：counter 为 2^32-2 时，下一次 Now 必须正常给出 2^32-1，
// 不能提前进位；再下一次才借位到 Wall 并回到 0，且定长编码宽度不变。
//
// 公开 API 没法直接注入 counter/物理时钟，所以从落盘状态构造：Wall 取
// 一个远在未来的 13 位毫秒值，使 Now 走“物理时间不前进”的 Counter 分支。
// 这同时覆盖 maxCounter=2^32-2 的变异（S14）：它会在第一次 Now 就提前进位。
func TestHLCCounterBoundaryCarriesIntoWall(t *testing.T) {
	const (
		wall        = int64(9_000_000_000_000) // 2255 年，仍在 13 位编码范围内
		lastCounter = uint32(4_294_967_294)    // 2^32-2
		maxUint32   = uint32(4_294_967_295)    // 2^32-1
		node        = "node-boundary"
	)
	path := filepath.Join(t.TempDir(), "clock.json")
	// diskState 的 JSON 字段；Node 只用于排查，时钟身份以 New 参数为准。
	data, err := json.Marshal(map[string]any{
		"wall":    wall,
		"counter": lastCounter,
		"node":    "persisted-node",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	c, err := hlc.New(node, path)
	if err != nil {
		t.Fatalf("hlc.New: %v", err)
	}
	if got := c.Last(); got.Wall != wall || got.Counter != lastCounter {
		t.Fatalf("载入状态 = %v，期望 Wall=%d Counter=%d", got, wall, lastCounter)
	}

	first := c.Now()
	if first.Wall != wall || first.Counter != maxUint32 {
		t.Fatalf("counter=2^32-2 后的第一个戳 = %v，期望 Wall=%d Counter=%d（不能提前进位）",
			first, wall, maxUint32)
	}
	if len(first.String()) != 13+1+10+1+len(node) {
		t.Fatalf("编码宽度被破坏: %q", first.String())
	}

	second := c.Now()
	if second.Wall != wall+1 || second.Counter != 0 {
		t.Fatalf("counter 到 2^32-1 后的下一个戳 = %v，期望 Wall=%d Counter=0（借位到 Wall）",
			second, wall+1)
	}
	if hlc.Compare(second, first) <= 0 {
		t.Fatalf("进位后没有严格递增: first=%v second=%v", first, second)
	}
	if len(second.String()) != 13+1+10+1+len(node) {
		t.Fatalf("进位后编码宽度被破坏: %q", second.String())
	}
	if got := c.Last(); got != second {
		t.Fatalf("Last() = %v，期望等于第二个戳 %v", got, second)
	}

	// 进位后的 Wall 是 int64，不会回绕到负数。
	if second.Wall < 0 {
		t.Fatalf("进位后 Wall 溢出为负数: %d", second.Wall)
	}
}

// 额外覆盖 instruction.go 里其余“读前像失败/越界被吞”的缺口（S04/S05/S06）：
// 编辑类指令在前像读不出来时必须在入口拒绝，不能返回 nil 假装成功。
func TestEditOpsRequireReadablePreImage(t *testing.T) {
	cases := []struct {
		kind Kind
		op   Op
	}{
		{KindSedSubst, Op{Kind: KindSedSubst, Path: "missing.txt", From: 1, To: 1, Content: []byte("x\n")}},
		{KindSedInsert, Op{Kind: KindSedInsert, Path: "missing.txt", After: 1, Content: []byte("x\n")}},
		{KindSedDelete, Op{Kind: KindSedDelete, Path: "missing.txt", From: 1, To: 1}},
		{KindSplice, Op{Kind: KindSplice, Path: "missing.txt", Off: 0, Drop: 0, Content: []byte("x")}},
	}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			w := tempWorld(t)
			if err := tc.op.Apply(w); err == nil {
				t.Fatalf("%s 对不存在的文件返回 nil，读前像的错误被吞掉了", tc.kind)
			}
			files, err := w.List()
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 0 {
				t.Fatalf("%s 失败后留下了文件: %v", tc.kind, files)
			}
		})
	}
}

// sed_subst 的行号越界也必须报错，而不是被吞成 nil 后留下半成品（S05）。
func TestSedSubstOutOfRangeIsRejected(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("only\n")); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindSedSubst, Path: "a.txt", From: 5, To: 5, Content: []byte("x\n")}
	if err := op.Apply(w); err == nil {
		t.Fatal("sed_subst 行号越界返回 nil，期望报错")
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "only\n" {
		t.Fatalf("失败的 sed_subst 改动了文件: %q", got)
	}
}
