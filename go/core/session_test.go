package core

import (
	"bytes"
	"strings"
	"testing"
)

// rec 造一条合法的、接在 parent 后面的外部记录。
// 用 KindExternal：它不改世界，所以不需要恢复数据，测试关注的是链的形状。
func rec(id, parent string) Record {
	var parents []string
	if parent != "" {
		parents = []string{parent}
	}
	return Record{
		ID:             id,
		Parents:        parents,
		Service:        "router",
		ServiceVersion: "v1",
		Kind:           KindExternal,
		HLC:            HLC{PhysicalMS: 1, Node: "n1"},
		Forward:        []byte(id),
	}
}

func mustOpen(t *testing.T, root string) *Session {
	t.Helper()
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustAppend(t *testing.T, s *Session, r Record) {
	t.Helper()
	if err := s.Append(r); err != nil {
		t.Fatalf("追加 %s 失败：%v", r.ID, err)
	}
}

// —— 打开 ——

// 没有名字的线程在重启后找不回来，所以拒绝。
func TestOpenNeedsRoot(t *testing.T) {
	if _, err := Open(""); err == nil {
		t.Fatal("没有名字的线程被接受了")
	}
}

// —— append ——

// 空线程的第一条记录不能有父节点。
func TestFirstRecordMustHaveNoParent(t *testing.T) {
	s := mustOpen(t, "thread-1")
	if err := s.Append(rec("a", "ghost")); err == nil {
		t.Fatal("空线程接受了带父节点的记录")
	}
}

// 记录必须接在当前 head 后面，父节点不能由调用方随口指定。
func TestAppendMustFollowHead(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("b", "a"))

	if err := s.Append(rec("c", "a")); err == nil {
		t.Fatal("接在非 head 的记录后面被接受了")
	}
	if s.Head() != "b" {
		t.Fatalf("失败的追加不该移动 head，得到 %q", s.Head())
	}
}

// 合并没有实现，所以多父节点必须被拒绝。
func TestMergeIsRefused(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))

	r := rec("m", "a")
	r.Parents = []string{"a", "a"}
	if err := s.Append(r); err == nil {
		t.Fatal("多父节点被接受了")
	}
}

// 链上只收形状合法的记录。
func TestAppendValidatesRecord(t *testing.T) {
	s := mustOpen(t, "thread-1")
	bad := rec("a", "")
	bad.Service = ""
	if err := s.Append(bad); err == nil {
		t.Fatal("缺少 Service 的记录被接受了")
	}
}

// 同一份记录不能上链两次。
func TestDuplicateRecordIsRefused(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("b", "a"))

	if err := s.Append(rec("a", "b")); err == nil {
		t.Fatal("重复的记录被接受了")
	}
}

// —— 切到别处 ——

// 切到不存在的记录必须拒绝。
func TestCheckoutUnknownIsRefused(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	if err := s.Checkout("ghost"); err == nil {
		t.Fatal("切到了不存在的记录")
	}
}

// 切除后缀：head 回到更早的点，被切掉的仍然在链上。
func TestTruncateKeepsSuffixOnTheChain(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("b", "a"))
	mustAppend(t, s, rec("c", "b"))

	if err := s.Checkout("a"); err != nil {
		t.Fatal(err)
	}
	mustAppend(t, s, rec("d", "a"))

	path, err := s.Path("d")
	if err != nil {
		t.Fatal(err)
	}
	if len(path) != 2 || path[0].ID != "a" || path[1].ID != "d" {
		t.Fatalf("d 的路径应当是 a→d，得到 %v", ids(path))
	}
	// 被切掉的那一段没有消失：append-only 是「不删」，不是「不能回头」。
	if _, ok := s.Get("b"); !ok {
		t.Fatal("被切掉的 b 不见了")
	}
	if _, ok := s.Get("c"); !ok {
		t.Fatal("被切掉的 c 不见了")
	}
}

// 分叉：从同一个点可以长出两条，互不影响。
func TestForkGrowsTwoBranches(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("x", "a"))

	if err := s.Checkout("a"); err != nil {
		t.Fatal(err)
	}
	mustAppend(t, s, rec("y", "a"))

	px, err := s.Path("x")
	if err != nil {
		t.Fatal(err)
	}
	py, err := s.Path("y")
	if err != nil {
		t.Fatal(err)
	}
	if ids(px)[len(px)-1] != "x" || ids(py)[len(py)-1] != "y" {
		t.Fatalf("两条分支的末端不对：%v / %v", ids(px), ids(py))
	}
	if s.Head() != "y" {
		t.Fatalf("head 应当是最后追加的 y，得到 %q", s.Head())
	}
}

// 路径是从最老到 id，含 id 自己。
func TestPathIsChronological(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("b", "a"))
	mustAppend(t, s, rec("c", "b"))

	path, err := s.Path("c")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(ids(path), ","), "a,b,c"; got != want {
		t.Fatalf("路径 = %q，想要 %q", got, want)
	}
}

// —— 重启 ——

// 重启后 head 还在原处：这就是「重启不是第四个动作」。
func TestRestartKeepsHead(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("b", "a"))

	var buf bytes.Buffer
	if err := s.Save(&buf); err != nil {
		t.Fatal(err)
	}

	again, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if again.Root() != "thread-1" {
		t.Fatalf("root 变了：%q", again.Root())
	}
	if again.Head() != "b" {
		t.Fatalf("重启后 head 应当是 b，得到 %q", again.Head())
	}

	// 重启后继续写，接的还是原来那个 head。
	mustAppend(t, again, rec("c", "b"))
	if again.Head() != "c" {
		t.Fatalf("重启后追加失败，head = %q", again.Head())
	}
}

// 「切过后缀」这件事本身也要留在文件里，否则重启后 head 会跳回去。
func TestRestartKeepsTruncation(t *testing.T) {
	s := mustOpen(t, "thread-1")
	mustAppend(t, s, rec("a", ""))
	mustAppend(t, s, rec("b", "a"))
	if err := s.Checkout("a"); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := s.Save(&buf); err != nil {
		t.Fatal(err)
	}
	again, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if again.Head() != "a" {
		t.Fatalf("重启后 head 应当停在切回的 a，得到 %q", again.Head())
	}
	// 被切掉的部分仍然在，重启也一样。
	if _, ok := again.Get("b"); !ok {
		t.Fatal("重启后丢了被切掉的记录")
	}
}

// 两份事件流混在一起必须拒绝，否则链会接错。
func TestLoadRefusesMixedRoots(t *testing.T) {
	var buf bytes.Buffer
	for _, root := range []string{"thread-1", "thread-2"} {
		s := mustOpen(t, root)
		mustAppend(t, s, rec("a", ""))
		if err := s.Save(&buf); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(&buf); err == nil {
		t.Fatal("混了两个线程的事件流被接受了")
	}
}

// 文件坏了要报错，不能装作空链。
func TestLoadRefusesGarbage(t *testing.T) {
	if _, err := Load(strings.NewReader("这不是 json\n")); err == nil {
		t.Fatal("坏文件被当成了空链")
	}
	if _, err := Load(strings.NewReader("")); err == nil {
		t.Fatal("空文件被当成了有效链")
	}
}

func ids(rs []Record) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.ID
	}
	return out
}
