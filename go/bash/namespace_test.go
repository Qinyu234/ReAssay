package bash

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

func TestSiblingProjectIsInvisibleEvenWhenOnDisk(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()
	if err := w.CreateDir("other"); err != nil {
		t.Fatal(err)
	}
	sibling := filepath.Join(filepath.Dir(w.Root()), "other")
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, script := range []string{"cd /alice/other", "ls /alice/other"} {
		_, _, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
	}
}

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

	_, cwd, _, err = runNamespace(t, w, mount, cwd, "cd ../../.. ; pwd")
	if err != nil {
		t.Fatal(err)
	}
	if cwd != "/" {
		t.Fatalf("cwd = %q, want /", cwd)
	}
}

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

	if files, err := w.List(); err != nil || len(files) != 1 || files[0] != "a.txt" {
		t.Fatalf("world changed: %v, %v", files, err)
	}
}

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
		t.Fatalf("cwd after cd = %q, should be %q", cwd, mount.Path())
	}
}

func TestCdRejectsMissingComponentBeforeDotDot(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mount := testMount()
	_, cwd, _, err := runNamespace(t, w, mount, mount.Path(), "cd nope/..")
	if err == nil {
		t.Fatalf("cd nope/.. succeeded, cwd = %q", cwd)
	}
	if !errors.Is(err, ErrNotExist) {
		t.Fatalf("error should be ENOENT, got %v", err)
	}
	if cwd != mount.Path() {
		t.Fatalf("a failed cd must not move the view: %q", cwd)
	}
}
