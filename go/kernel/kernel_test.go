package kernel

// 这一组测试盯四件事：记录带归因和逻辑戳、组内失败要整组回滚、
// 受控保存的 409 语义、以及跨进程互斥真的成立。

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reassay/hlc"
	"reassay/world"
)

func openK(t *testing.T) *K {
	t.Helper()
	k, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	return k
}

func TestApplyWritesAttributedRecord(t *testing.T) {
	k := openK(t)
	receipt, err := k.Apply(Meta{Actor: ActorHuman, Cmd: "echo hi > a.txt"},
		[]world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hi\n")}})
	if err != nil {
		t.Fatalf("Apply：%v", err)
	}
	if receipt.Seq != 1 {
		t.Fatalf("seq = %d，想要 1", receipt.Seq)
	}
	if receipt.Stamp == "" {
		t.Fatal("回执里没有逻辑戳")
	}
	if got := mustRead(t, k, "a.txt"); got != "hi\n" {
		t.Fatalf("内容 = %q", got)
	}

	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("链上 %d 条记录，想要 1", len(records))
	}
	record := records[0]
	if record.Actor != string(ActorHuman) {
		t.Fatalf("actor = %q", record.Actor)
	}
	if record.Stamp != receipt.Stamp {
		t.Fatalf("回执的戳 %q 与记录里的 %q 不一致", receipt.Stamp, record.Stamp)
	}
	if _, err := hlc.ParseStamp(record.Stamp); err != nil {
		t.Fatalf("戳不是合法格式：%v", err)
	}
}

// 第二条指令越界 → 整组回滚，世界一个字节都不变，链上不留记录，也不留记号。
func TestApplyRollsBackWholeGroup(t *testing.T) {
	k := openK(t)
	ops := []world.Op{
		{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("one")},
		{Kind: world.KindSplice, Path: "a.txt", Off: 999, Drop: 1, Content: []byte("x")},
	}
	if _, err := k.Apply(Meta{Actor: ActorModel}, ops); err == nil {
		t.Fatal("越界的 splice 应当失败")
	}
	if _, err := k.World().ReadBytes("a.txt"); err == nil {
		t.Fatal("回滚之后 a.txt 不该存在")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("失败的组不该入链，却有 %d 条", len(records))
	}
	if _, interrupted, err := k.Interrupted(); err != nil {
		t.Fatal(err)
	} else if interrupted {
		t.Fatal("回滚成功后不该留中断记号")
	}
}

func TestApplyRefusesAnonymousChange(t *testing.T) {
	k := openK(t)
	_, err := k.Apply(Meta{}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}})
	if !errors.Is(err, ErrNoActor) {
		t.Fatalf("匿名改动应当被拒，得到 %v", err)
	}
}

func TestWriteFileConflict(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), ""); err != nil {
		t.Fatalf("首次保存：%v", err)
	}
	// 再用空 base 保存：文件已经存在，必须冲突。
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("已存在的文件配空 base 应当冲突，得到 %v", err)
	}
	// 用过期的 base：必须冲突。
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("stale"))); !errors.Is(err, ErrConflict) {
		t.Fatalf("过期 base 应当冲突，得到 %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "v1" {
		t.Fatalf("冲突之后内容被改了：%q", got)
	}
	// 用正确的 base：成功。
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("v1"))); err != nil {
		t.Fatalf("正确 base 应当成功：%v", err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("两次成功保存应当有两条记录，实际 %d", len(records))
	}
}

// 保存要落成最小差异，不是整文件重写——否则「谁改了这一行」就查不出来了。
func TestWriteFileUsesMinimalSplice(t *testing.T) {
	k := openK(t)
	base := []byte("hello world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", base, ""); err != nil {
		t.Fatal(err)
	}
	next := []byte("hello brave world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", next, Digest(base)); err != nil {
		t.Fatal(err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if got := last.Pairs[0].Forward.Kind; got != world.KindSplice {
		t.Fatalf("保存用了 %s，想要 %s", got, world.KindSplice)
	}
	if got := mustRead(t, k, "a.txt"); got != string(next) {
		t.Fatalf("内容 = %q", got)
	}
}

// 内容没变就不该产生记录：链是证据，不是日志流水。
func TestWriteFileNoOpProducesNoRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), Digest([]byte("same"))); err != nil {
		t.Fatal(err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("没改动却有 %d 条记录", len(records))
	}
}

// 两次写入的戳必须严格递增：跨设备比较靠它。
func TestStampsIncrease(t *testing.T) {
	k := openK(t)
	first, err := k.Apply(Meta{Actor: ActorModel}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("1")}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := k.Apply(Meta{Actor: ActorModel}, []world.Op{{Kind: world.KindRedirect, Path: "b.txt", Content: []byte("2")}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := hlc.ParseStamp(first.Stamp)
	if err != nil {
		t.Fatal(err)
	}
	b, err := hlc.ParseStamp(second.Stamp)
	if err != nil {
		t.Fatal(err)
	}
	if hlc.Compare(a, b) >= 0 {
		t.Fatalf("第二次的戳没有更大：%s >= %s", a, b)
	}
}

// 节点标识必须跨打开稳定（换进程不能换身份），否则跨设备比较会乱。
func TestNodeIDIsStable(t *testing.T) {
	root := t.TempDir()
	first, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}}); err != nil {
		t.Fatal(err)
	}
	records, err := second.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	nodeOf := func(stamp string) string {
		s, err := hlc.ParseStamp(stamp)
		if err != nil {
			t.Fatal(err)
		}
		return s.Node
	}
	if got, want := nodeOf(records[0].Stamp), nodeOf(mustStamp(t, first)); got != want {
		t.Fatalf("两次打开拿到了不同节点：%q vs %q", got, want)
	}
}

func mustStamp(t *testing.T, k *K) string {
	t.Helper()
	return k.clock.Last().String()
}

// 跨进程互斥：父进程持锁时，子进程必须拿不到。
func TestLockIsHeldAcrossProcesses(t *testing.T) {
	if os.Getenv("KERNEL_LOCK_HELPER") != "" {
		t.Skip("这是子进程里的辅助测试")
	}
	path := filepath.Join(t.TempDir(), "lock")
	held := newLocker(path)
	if err := held.acquire(time.Second); err != nil {
		t.Fatalf("父进程拿锁：%v", err)
	}
	defer held.release()

	cmd := exec.Command(os.Args[0], "-test.run=TestLockHelper", "-test.v")
	cmd.Env = append(os.Environ(), "KERNEL_LOCK_HELPER=1", "KERNEL_LOCK_PATH="+path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("子进程应当报告拿不到锁，却失败了：%v\n%s", err, out)
	}
	if !strings.Contains(string(out), "LOCKED") {
		t.Fatalf("子进程输出里没有 LOCKED：\n%s", out)
	}
}

// TestLockHelper 是子进程里的那一半：拿不到锁就打 LOCKED 退出。
func TestLockHelper(t *testing.T) {
	if os.Getenv("KERNEL_LOCK_HELPER") == "" {
		t.Skip("只在 TestLockIsHeldAcrossProcesses 起的子进程里跑")
	}
	other := newLocker(os.Getenv("KERNEL_LOCK_PATH"))
	if err := other.acquire(300 * time.Millisecond); err != nil {
		fmt.Println("LOCKED:", err)
		return
	}
	other.release()
	t.Fatal("父进程持锁时子进程不该拿到")
}

func mustRead(t *testing.T, k *K, path string) string {
	t.Helper()
	b, err := k.World().ReadBytes(path)
	if err != nil {
		t.Fatalf("读 %s：%v", path, err)
	}
	return string(b)
}
