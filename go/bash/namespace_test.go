package bash

// 虚拟命名空间的执行语义（core/NAMESPACE.md N1–N5）。
//
// 这里构造一个真实的 Mount，把每一步连同视角按顺序跑完——filesystem 也是这么
// 做的。路径在 exec 入口一次性从虚拟坐标翻成世界相对坐标，链里落下的仍然
// 是相对路径。

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/world"
)

func testMount() Mount {
	return Mount{Owner: "alice", Project: "proj"}
}

// runNamespace 跑一段脚本，返回输出、结束时的视角、最后一小段的退出码。
// 出错即停：与 filesystem 一样，错误优先于后面的 && / || 判断。
func runNamespace(t *testing.T, w *world.World, mount Mount, cwd, script string) (string, string, int, error) {
	t.Helper()
	parsed, err := ParseScript(script)
	if err != nil {
		t.Fatalf("ParseScript(%q): %v", script, err)
	}
	var out strings.Builder
	exit := 0
	for _, atom := range parsed.Atoms {
		text, code, _, next, err := Run(context.Background(), w, atom, cwd, mount)
		out.WriteString(text)
		cwd = next
		exit = code
		if err != nil {
			return out.String(), cwd, exit, err
		}
	}
	return out.String(), cwd, exit, nil
}

func newNamespaceWorld(t *testing.T, files map[string]string) *world.World {
	t.Helper()
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := w.WriteBytes(name, []byte(content)); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
	}
	return w
}

func wantNotExist(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected ENOENT, got success")
	}
	if !errors.Is(err, ErrNotExist) {
		t.Fatalf("error = %v, want ENOENT", err)
	}
}

// N1/N2：虚拟根与账户层是合成的。cd 进去成功，ls 只有一个名字，pwd 是虚拟路径。
func TestSyntheticRootAndAccountLayers(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{"a.txt": "x\n"})
	mount := testMount()

	out, cwd, exit, err := runNamespace(t, w, mount, mount.Path(), "cd / ; ls ; pwd")
	if err != nil || exit != 0 {
		t.Fatalf("exit = %d, err = %v", exit, err)
	}
	if cwd != "/" {
		t.Fatalf("cwd = %q, want /", cwd)
	}
	if out != "alice/\n/\n" {
		t.Fatalf("output = %q", out)
	}

	out, cwd, _, err = runNamespace(t, w, mount, mount.Path(), "cd /alice ; ls ; pwd")
	if err != nil {
		t.Fatal(err)
	}
	if cwd != "/alice" {
		t.Fatalf("cwd = %q, want /alice", cwd)
	}
	if out != "proj/\n/alice\n" {
		t.Fatalf("output = %q", out)
	}
}

// 挂载点等于工程根：pwd 是虚拟路径，ls 看到的是真实文件。
func TestMountPointShowsRealFiles(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{"a.txt": "one\n", "d/b.txt": "two\n"})
	mount := testMount()

	out, cwd, _, err := runNamespace(t, w, mount, "/", "cd /alice/proj ; ls ; pwd")
	if err != nil {
		t.Fatal(err)
	}
	if cwd != "/alice/proj" {
		t.Fatalf("cwd = %q", cwd)
	}
	if out != "a.txt\nd/\n/alice/proj\n" {
		t.Fatalf("output = %q", out)
	}
	if strings.Contains(out, w.Root()) {
		t.Fatalf("pwd leaked the host root: %q", out)
	}
}

// 不 cd 时 pwd 就是挂载点；输出里不能出现宿主路径的任何片段。
func TestPwdAtMountIsVirtual(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()

	out, cwd, exit, err := runNamespace(t, w, mount, mount.Path(), "pwd")
	if err != nil || exit != 0 {
		t.Fatalf("exit = %d, err = %v", exit, err)
	}
	if out != mount.Path()+"\n" {
		t.Fatalf("pwd = %q, want %q", out, mount.Path()+"\n")
	}
	if cwd != mount.Path() {
		t.Fatalf("cwd = %q, want %q", cwd, mount.Path())
	}
	if strings.Contains(out, w.Root()) {
		t.Fatalf("pwd leaked the host root %q: %q", w.Root(), out)
	}
}

// N1：挂载点之外是 ENOENT，不是「拒绝访问」。
func TestOutsideMountIsMissing(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()

	for _, script := range []string{"cd /etc", "cd /tmp", "ls /etc", "cat /etc/passwd", "find /etc", "cat C:/Windows/win.ini"} {
		_, cwd, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
		if cwd != mount.Path() {
			t.Errorf("%q moved cwd to %q", script, cwd)
		}
	}
}

// N1：同一注册名下的兄弟项目不出现——即使磁盘上真实存在，也列不出、进不去。
func TestSiblingProjectIsInvisibleEvenWhenOnDisk(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()
	// 真实存在的同名目录：如果实现偷懒去问世界，就会误判它可达。
	if err := w.CreateDir("other"); err != nil {
		t.Fatal(err)
	}
	// 宿主上的兄弟目录也一样：命名空间不按宿主路径拼接。
	sibling := filepath.Join(filepath.Dir(w.Root()), "other")
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, script := range []string{"cd /alice/other", "ls /alice/other"} {
		_, _, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
	}
}

// N2：`..` 从挂载点向上到账户层、虚拟根；到根后夹住，exit 0。
func TestDotDotWalksUpAndClampsAtRoot(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()

	cases := []struct {
		from string
		want string
	}{
		{mount.Path(), "/alice"},
		{"/alice", "/"},
		{"/", "/"},
	}
	for _, c := range cases {
		_, cwd, exit, err := runNamespace(t, w, mount, c.from, "cd .. ; pwd")
		if err != nil || exit != 0 {
			t.Fatalf("from %q: exit = %d, err = %v", c.from, exit, err)
		}
		if cwd != c.want {
			t.Errorf("from %q: cwd = %q, want %q", c.from, cwd, c.want)
		}
	}
}

// N2：挂载点之下连续 `..` 先回到挂载点；越过虚拟根则夹在 `/`，不会掉到宿主目录。
func TestDotDotBelowMountStaysInVirtualSpace(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.CreateDir("a/b"); err != nil {
		t.Fatal(err)
	}
	if err := w.CreateDir("a/b/c"); err != nil {
		t.Fatal(err)
	}

	_, cwd, _, err := runNamespace(t, w, mount, mount.Path(), "cd a/b/c ; cd ../../..")
	if err != nil {
		t.Fatal(err)
	}
	if cwd != mount.Path() {
		t.Fatalf("cwd = %q, want mount point %q", cwd, mount.Path())
	}

	// 再往上：账户层 -> 根；多余的一次夹在根。
	_, cwd, _, err = runNamespace(t, w, mount, cwd, "cd ../../.. ; pwd")
	if err != nil {
		t.Fatal(err)
	}
	if cwd != "/" {
		t.Fatalf("cwd = %q, want /", cwd)
	}
}

// N1：根与账户层只支持 cd / ls / pwd。读写和执行一律 ENOENT。
func TestSyntheticLayersRefuseReadsWritesAndMoves(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{"a.txt": "x\n"})
	mount := testMount()

	for _, from := range []string{"/", "/alice"} {
		for _, script := range []string{"cat x", "echo hi > x", "mv a.txt b.txt"} {
			_, cwd, _, err := runNamespace(t, w, mount, from, script)
			wantNotExist(t, err)
			if cwd != from {
				t.Errorf("%s at %q moved cwd to %q", script, from, cwd)
			}
		}
	}

	// 世界没有被这些失败的命令碰过。
	if files, err := w.List(); err != nil || len(files) != 1 || files[0] != "a.txt" {
		t.Fatalf("world changed: %v, %v", files, err)
	}
}

// 挂载点之下仍然走真实世界：cd 进子目录后读写都正常，链里记相对路径。
func TestBelowMountUsesTheWorld(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{"d/a.txt": "one\n"})
	mount := testMount()

	out, cwd, _, err := runNamespace(t, w, mount, mount.Path(), "cd d ; cat a.txt ; echo two > b.txt ; pwd")
	if err != nil {
		t.Fatal(err)
	}
	if cwd != mount.Virtual("d") {
		t.Fatalf("cwd = %q, want %q", cwd, mount.Virtual("d"))
	}
	if out != "one\n/alice/proj/d\n" {
		t.Fatalf("output = %q", out)
	}
	if content, err := w.Read("d/b.txt"); err != nil || content != "two\n" {
		t.Fatalf("d/b.txt = %q, %v", content, err)
	}
}

// 重定向目标在挂载点之外是 ENOENT；父目录检查用的是转换后的相对路径。
func TestRedirectOutsideMountIsMissing(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()

	for _, script := range []string{"echo hi > /etc/x", "echo hi > /alice/x"} {
		_, _, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
	}
	if files, _ := w.List(); len(files) != 0 {
		t.Fatalf("world gained files: %v", files)
	}
}

// N4：pwd 用虚拟坐标，链里落下的仍是世界相对路径。
func TestChainPathsStayWorldRelative(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	if err := w.CreateDir("d"); err != nil {
		t.Fatal(err)
	}
	mount := testMount()
	script, err := ParseScript("cd d && echo x > b.txt")
	if err != nil {
		t.Fatal(err)
	}

	cwd := mount.Path()
	var pairs []world.Pair
	for _, atom := range script.Atoms {
		_, _, atomPairs, next, err := Run(context.Background(), w, atom, cwd, mount)
		if err != nil {
			t.Fatal(err)
		}
		cwd = next
		pairs = append(pairs, atomPairs...)
	}
	if len(pairs) != 1 {
		t.Fatalf("pairs = %d, want 1", len(pairs))
	}
	if got := pairs[0].Forward.Path; got != "d/b.txt" {
		t.Fatalf("chain path = %q, want d/b.txt", got)
	}
}

// N3：cp/mv 的目标也按当前虚拟 cwd 解析；落到挂载点之外是 ENOENT。
func TestCopiesAndMovesCannotLeaveTheMount(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{"a.txt": "x\n"})
	mount := testMount()

	for _, script := range []string{"cp a.txt /etc/b.txt", "mv a.txt /alice/b.txt"} {
		_, _, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
	}
	if files, _ := w.List(); len(files) != 1 || files[0] != "a.txt" {
		t.Fatalf("world changed: %v", files)
	}
}

// grep 的 glob 是相对于当前 cwd 的路径模式；find 的 -name 是名字模式，
// 不能被当成路径加前缀。
func TestGrepAndFindResolveFromCurrentDirectory(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{
		"d/a.txt": "one\n",
		"d/b.go":  "two\n",
		"top.txt": "one\n",
	})
	mount := testMount()

	out, _, _, err := runNamespace(t, w, mount, mount.Path(), "cd d ; grep -n one *.txt")
	if err != nil {
		t.Fatal(err)
	}
	if out != "d/a.txt:1:one\n" {
		t.Fatalf("grep output = %q", out)
	}

	out, _, _, err = runNamespace(t, w, mount, mount.Path(), "cd d ; find . -name *.txt")
	if err != nil {
		t.Fatal(err)
	}
	if out != "d/a.txt\n" {
		t.Fatalf("find output = %q", out)
	}
}

// `cd` 不带参数回项目根：回到工作区是这个动作在使用里的意思，不是回 `/`。
func TestCdWithoutArgumentReturnsToProjectRoot(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mount := testMount()
	if err := w.WriteBytes("a.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	out, cwd, code, err := runNamespace(t, w, mount, mount.Path()+"/sub", "cd")
	_ = out
	if err != nil || code != 0 {
		t.Fatalf("cd: code=%d err=%v", code, err)
	}
	if cwd != mount.Path() {
		t.Fatalf("cd 之后 cwd = %q，应当是 %q", cwd, mount.Path())
	}
}

// `cd nope/..` 必须失败：真 bash 逐段 chdir，先撞上不存在的 nope。
// 先折叠再检查会把它变成「成功的原地不动」，那等于给出一条探测存在性的路。
func TestCdRejectsMissingComponentBeforeDotDot(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mount := testMount()
	_, cwd, _, err := runNamespace(t, w, mount, mount.Path(), "cd nope/..")
	if err == nil {
		t.Fatalf("cd nope/.. 成功了，cwd = %q", cwd)
	}
	if !errors.Is(err, ErrNotExist) {
		t.Fatalf("错误应当是 ENOENT，实际 %v", err)
	}
	if cwd != mount.Path() {
		t.Fatalf("失败的 cd 不该移动视角：%q", cwd)
	}
}
