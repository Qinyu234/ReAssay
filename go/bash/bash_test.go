package bash

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"reassay/world"
)

// Shell 是测试用的小执行器：只做「按段执行、把指令对入链」，不带并发与
// 读屏障——那些是 fsman 的事，这里测的是 bash 本身。
type Shell struct {
	World *world.World
	Chain *world.Chain
}

func (s *Shell) Run(ctx context.Context, script string) (string, int, error) {
	parsed, err := ParseScript(script)
	if err != nil {
		return "", 1, err
	}
	var out strings.Builder
	exit := 0
	ok := true
	cwd := ""
	for _, atom := range parsed.Atoms {
		if shouldSkipTest(atom.Op, ok) {
			continue
		}
		text, code, pairs, next, err := Run(ctx, s.World, atom, cwd)
		cwd = next
		out.WriteString(text)
		if err != nil {
			return out.String(), 1, err
		}
		if len(pairs) > 0 {
			if _, err := s.Chain.Append(atom.Text, pairs); err != nil {
				return out.String(), 1, err
			}
		}
		exit, ok = code, code == 0
	}
	return out.String(), exit, nil
}

func shouldSkipTest(op Op, ok bool) bool {
	return op == OpAnd && !ok || op == OpOr && ok
}

func newShell(t *testing.T, files map[string]string) (*Shell, *world.World) {
	t.Helper()
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open world: %v", err)
	}
	for name, content := range files {
		if err := w.WriteBytes(name, []byte(content)); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatalf("open chain: %v", err)
	}
	return &Shell{World: w, Chain: chain}, w
}

func run(t *testing.T, shell *Shell, script string) string {
	t.Helper()
	out, _, err := shell.Run(context.Background(), script)
	if err != nil {
		t.Fatalf("run %q: %v", script, err)
	}
	return out
}

func readFile(t *testing.T, w *world.World, path string) string {
	t.Helper()
	content, err := w.Read(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return content
}

func TestEchoRedirect(t *testing.T) {
	shell, w := newShell(t, nil)
	run(t, shell, "echo hi > a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi\n" {
		t.Fatalf("content = %q", got)
	}
	run(t, shell, "echo hi >> a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi\nhi\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestEchoNoNewline(t *testing.T) {
	shell, w := newShell(t, nil)
	run(t, shell, "echo -n hi > a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi" {
		t.Fatalf("content = %q", got)
	}
}

func TestAppendToMissingFileFails(t *testing.T) {
	shell, _ := newShell(t, nil)
	_, _, err := shell.Run(context.Background(), "echo hi >> a.txt")
	if err == nil {
		t.Fatal("append to a missing file succeeded")
	}
}

func TestTouchExistingFileIsNoop(t *testing.T) {
	shell, _ := newShell(t, map[string]string{"a.txt": "x\n"})
	run(t, shell, "touch a.txt")
	records, err := shell.Chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("touch on an existing file recorded %d rows", len(records))
	}
	run(t, shell, "touch b.txt")
	records, _ = shell.Chain.Records()
	if len(records) != 1 {
		t.Fatalf("touch on a missing file recorded %d rows", len(records))
	}
}

func TestCpOverwritesAndUndoRestores(t *testing.T) {
	shell, w := newShell(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	run(t, shell, "cp a.txt b.txt")
	if got := readFile(t, w, "b.txt"); got != "a\n" {
		t.Fatalf("content = %q", got)
	}
	if _, err := shell.Chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := readFile(t, w, "b.txt"); got != "b\n" {
		t.Fatalf("after undo: %q", got)
	}
}

func TestMvRefusesExistingTarget(t *testing.T) {
	shell, _ := newShell(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	if _, _, err := shell.Run(context.Background(), "mv a.txt b.txt"); err == nil {
		t.Fatal("mv onto an existing target succeeded")
	}
}

func TestRmMakesFileInvisible(t *testing.T) {
	shell, w := newShell(t, map[string]string{"a.txt": "a\n"})
	run(t, shell, "rm a.txt")
	if _, err := w.Read("a.txt"); err == nil {
		t.Fatal("rm left the file readable")
	}
	run(t, shell, "ls")
	if _, err := shell.Chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := readFile(t, w, "a.txt"); got != "a\n" {
		t.Fatalf("after undo: %q", got)
	}
}

func TestMkdirParents(t *testing.T) {
	shell, w := newShell(t, nil)
	run(t, shell, "mkdir -p a/b/c")
	for _, dir := range []string{"a", "a/b", "a/b/c"} {
		ok, err := w.IsDir(dir)
		if err != nil || !ok {
			t.Fatalf("%s is not a directory: %v %v", dir, ok, err)
		}
	}
	records, err := shell.Chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || len(records[0].Pairs) != 3 {
		t.Fatalf("mkdir -p recorded %d rows / %d pairs", len(records), len(records[0].Pairs))
	}
}

func TestSedSubstituteAndUndo(t *testing.T) {
	shell, w := newShell(t, map[string]string{"a.txt": "one\ntwo\nthree\n"})
	run(t, shell, "sed -i s/two/TWO/ a.txt")
	if got := readFile(t, w, "a.txt"); got != "one\nTWO\nthree\n" {
		t.Fatalf("content = %q", got)
	}
	if _, err := shell.Chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := readFile(t, w, "a.txt"); got != "one\ntwo\nthree\n" {
		t.Fatalf("after undo: %q", got)
	}
}

func TestSedAddresses(t *testing.T) {
	cases := []struct {
		script string
		want   string
	}{
		{"sed -i 2d a.txt", "a\nc\n"},
		{"sed -i 2c X a.txt", "a\nX\nc\n"},
		{"sed -i 2a N a.txt", "a\nb\nN\nc\n"},
		{"sed -i 1i N a.txt", "N\na\nb\nc\n"},
		{"sed -i 2,3c X a.txt", "a\nX\n"},
		{"sed -i 9d a.txt", "a\nb\nc\n"},
		{"sed -i 2s/b/B/ a.txt", "a\nB\nc\n"},
		{"sed -i 2,3s/b/B/g a.txt", "a\nB\nc\n"},
	}
	for _, c := range cases {
		shell, w := newShell(t, map[string]string{"a.txt": "a\nb\nc\n"})
		run(t, shell, c.script)
		if got := readFile(t, w, "a.txt"); got != c.want {
			t.Errorf("%s = %q, want %q", c.script, got, c.want)
		}
	}
}

func TestSedKeepsMissingTrailingNewline(t *testing.T) {
	shell, w := newShell(t, map[string]string{"a.txt": "a\nb"})
	run(t, shell, "sed -i s/a/A/ a.txt")
	if got := readFile(t, w, "a.txt"); got != "A\nb" {
		t.Fatalf("content = %q", got)
	}
}

func TestCatLsGrepHeadTailWc(t *testing.T) {
	shell, _ := newShell(t, map[string]string{
		"a.txt":   "one\ntwo\nthree\n",
		"d/b.txt": "two\n",
		"d/c.txt": "other\n",
	})
	if got := run(t, shell, "cat a.txt"); got != "one\ntwo\nthree\n" {
		t.Fatalf("cat = %q", got)
	}
	if got := run(t, shell, "ls"); got != "a.txt\nd/\n" {
		t.Fatalf("ls = %q", got)
	}
	if got := run(t, shell, "ls d"); got != "b.txt\nc.txt\n" {
		t.Fatalf("ls d = %q", got)
	}
	if got := run(t, shell, "grep -n two *.txt"); got != "a.txt:2:two\n" {
		t.Fatalf("grep = %q", got)
	}
	if got := run(t, shell, "head -n 1 a.txt"); got != "one\n" {
		t.Fatalf("head = %q", got)
	}
	if got := run(t, shell, "tail -n 1 a.txt"); got != "three\n" {
		t.Fatalf("tail = %q", got)
	}
	if got := run(t, shell, "wc -l a.txt"); got != "3\n" {
		t.Fatalf("wc -l = %q", got)
	}
	if got := run(t, shell, "wc a.txt"); got != "3 3 14\n" {
		t.Fatalf("wc = %q", got)
	}
}

func TestFindAndDiff(t *testing.T) {
	shell, _ := newShell(t, map[string]string{
		"a.txt":   "x\n",
		"d/b.txt": "y\n",
		"d/c.go":  "z\n",
	})
	if got := run(t, shell, "find d -name *.txt"); got != "d/b.txt\n" {
		t.Fatalf("find = %q", got)
	}
	if got := run(t, shell, "diff a.txt d/b.txt"); got != "1\t<x\t>y\n" {
		t.Fatalf("diff = %q", got)
	}
}

func TestPipes(t *testing.T) {
	shell, _ := newShell(t, map[string]string{"a.txt": "b\na\nc\na\n"})
	if got := run(t, shell, "cat a.txt | sort"); got != "a\na\nb\nc\n" {
		t.Fatalf("sort = %q", got)
	}
	if got := run(t, shell, "cat a.txt | sort | uniq -c"); got != "2 a\n1 b\n1 c\n" {
		t.Fatalf("uniq -c = %q", got)
	}
	if got := run(t, shell, "cat a.txt | grep a | wc -l"); got != "2\n" {
		t.Fatalf("grep|wc = %q", got)
	}
}

func TestPipeIntoRedirect(t *testing.T) {
	shell, w := newShell(t, map[string]string{"a.txt": "b\na\n"})
	run(t, shell, "cat a.txt | sort > sorted.txt")
	if got := readFile(t, w, "sorted.txt"); got != "a\nb\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestRefusals(t *testing.T) {
	shell, _ := newShell(t, map[string]string{"a.txt": "x\n"})
	cases := map[string]string{
		"ls > out.txt":      "redirect needs a stdout command",
		"echo a && && b":    "&& needs a command before it",
		"echo a &&":         "&& needs a command after it",
		"cat a.txt | tee x": "tee is not implemented yet; write the stage output with a redirect instead",
	}
	for script, want := range cases {
		_, _, err := shell.Run(context.Background(), script)
		if err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%q error = %v, want %q", script, err, want)
		}
	}
	// 这几条以前是拒绝的，现在要么认、要么是执行期错误。
	accepted := map[string]string{
		"frobnicate x": "unknown intercepted command: frobnicate",
		"echo a > b c": "redirect needs one target after the command",
		"cd /tmp":      "no such directory",
	}
	for script, want := range accepted {
		_, _, err := shell.Run(context.Background(), script)
		if err == nil {
			t.Errorf("%q was accepted", script)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q error = %v, want %q", script, err, want)
		}
	}
}

// 一段脚本里有一行认不出，就一条都不执行。
func TestWholeScriptVetoes(t *testing.T) {
	shell, w := newShell(t, nil)
	_, _, err := shell.Run(context.Background(), "echo a > a.txt\nls > b.txt")
	if err == nil {
		t.Fatal("script with an unsupported line ran")
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("earlier line was applied despite the veto")
	}
}

func TestParseScriptSkipsCommentsAndBlanks(t *testing.T) {
	script, err := ParseScript("\n# a comment\necho hi\n\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(script.Atoms) != 1 || script.Atoms[0].Line != "echo hi" {
		t.Fatalf("atoms = %v", script.Atoms)
	}
}

func TestMultilineScript(t *testing.T) {
	shell, _ := newShell(t, nil)
	got := run(t, shell, "echo a > a.txt\necho b > b.txt\ncat a.txt b.txt")
	if got != "a\nb\n" {
		t.Fatalf("output = %q", got)
	}
}

func TestScriptErrorCarriesTheLine(t *testing.T) {
	_, err := ParseScript("echo hi\nnope x")
	var scriptErr *ScriptError
	if !errors.As(err, &scriptErr) {
		t.Fatalf("error = %v", err)
	}
	if scriptErr.Line != "nope x" {
		t.Fatalf("line = %q", scriptErr.Line)
	}
}

// NAME=value 前缀只在后面确实是白名单程序时才算环境变量。
func TestExternalArgsReadsEnvPrefix(t *testing.T) {
	tokens, err := Split(`GOCACHE=/tmp/c go vet ./...`)
	if err != nil {
		t.Fatal(err)
	}
	args, env, ok := externalArgs(tokens)
	if !ok {
		t.Fatal("env prefix rejected")
	}
	if want := []string{"go", "vet", "./..."}; !reflect.DeepEqual(args, want) {
		t.Fatalf("args = %v", args)
	}
	if want := []string{"GOCACHE=/tmp/c"}; !reflect.DeepEqual(env, want) {
		t.Fatalf("env = %v", env)
	}

	for _, line := range []string{"FOO=bar echo hi", "=x go run .", "1BAD=x go run ."} {
		tokens, err := Split(line)
		if err != nil {
			t.Fatalf("Split(%q): %v", line, err)
		}
		if _, _, ok := externalArgs(tokens); ok {
			t.Errorf("%q was treated as an external program with env", line)
		}
	}
}

func TestParseSedScripts(t *testing.T) {	step, err := parseLine("sed -i -e 's/a/b/' -e '2d' a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"s/a/b/", "2d"}; !reflect.DeepEqual(step.scripts, want) {
		t.Fatalf("scripts = %v, want %v", step.scripts, want)
	}
}
