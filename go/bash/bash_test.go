package bash

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"reassay/world"
)

func TestParseScriptSkipsCommentsAndBlanks(t *testing.T) {
	script, err := ParseScript("\n# a comment\necho hi\n\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(script.Atoms) != 1 || script.Atoms[0].Line != "echo hi" {
		t.Fatalf("atoms = %v", script.Atoms)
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

func TestParseSedScripts(t *testing.T) {
	step, err := parseLine("sed -i -e 's/a/b/' -e '2d' a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"s/a/b/", "2d"}; !reflect.DeepEqual(step.scripts, want) {
		t.Fatalf("scripts = %v, want %v", step.scripts, want)
	}
}

// `>` / `>>` 不建父目录：和真 bash 一样在父目录缺失时报错。
func TestRedirectNeedsExistingParent(t *testing.T) {
	for _, op := range []string{">", ">>"} {
		w, err := world.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		script, err := ParseScript("echo x " + op + " a/b")
		if err != nil {
			t.Fatal(err)
		}
		mount := testMount()
		_, exit, _, _, err := Run(context.Background(), w, script.Atoms[0], mount.Path(), mount)
		if err == nil || err.Error() != "bash: a/b: No such file or directory" {
			t.Fatalf("%s: err = %v", op, err)
		}
		if exit != 1 {
			t.Fatalf("%s: exit = %d", op, exit)
		}
		if exists, _ := w.ExistsFile("a/b"); exists {
			t.Fatalf("%s: a/b 不该被建出来", op)
		}
		if isDir, _ := w.IsDir("a"); isDir {
			t.Fatalf("%s: 父目录 a 不该被建出来", op)
		}
	}
}

// runOne 跑一条单命令脚本，返回退出码和入链的指令对。
func runOne(t *testing.T, w *world.World, line string) (int, []world.Pair, error) {
	t.Helper()
	script, err := ParseScript(line)
	if err != nil {
		t.Fatalf("ParseScript(%q): %v", line, err)
	}
	if len(script.Atoms) != 1 {
		t.Fatalf("%q parsed into %d atoms", line, len(script.Atoms))
	}
	_, exit, pairs, _, err := Run(context.Background(), w, script.Atoms[0], testMount().Path(), testMount())
	return exit, pairs, err
}

// touch 和真 bash 一样：父目录不在就报错，不能悄悄建出 a/（目录不入链）。
func TestTouchNeedsExistingParent(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exit, pairs, err := runOne(t, w, "touch a/b")
	if err == nil {
		t.Fatal("touch 在父目录缺失时成功了")
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("失败的命令不该产生指令：%v", pairs)
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("touch 建出了父目录 a/")
	}
	if files, _ := w.List(); len(files) != 0 {
		t.Fatalf("世界多出了东西：%v", files)
	}
}

// cp 的目标父目录不在时同样报错，不能靠 WriteBytes 悄悄建目录。
func TestCpNeedsExistingParent(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("src", []byte("x")); err != nil {
		t.Fatal(err)
	}
	exit, pairs, err := runOne(t, w, "cp src a/dst")
	if err == nil {
		t.Fatal("cp 在目标父目录缺失时成功了")
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("失败的命令不该产生指令：%v", pairs)
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("cp 建出了父目录 a/")
	}
	if files, _ := w.List(); len(files) != 1 || files[0] != "src" {
		t.Fatalf("世界被动过：%v", files)
	}
}

// mv 由 world.Rename 拦：目标父目录缺失时报错且不建目录。
func TestMvNeedsExistingParent(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("src", []byte("x")); err != nil {
		t.Fatal(err)
	}
	exit, pairs, err := runOne(t, w, "mv src a/dst")
	if err == nil {
		t.Fatal("mv 在目标父目录缺失时成功了")
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("失败的命令不该产生指令：%v", pairs)
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("mv 建出了父目录 a/")
	}
	if files, _ := w.List(); len(files) != 1 || files[0] != "src" {
		t.Fatalf("世界被动过：%v", files)
	}
}

// 父目录存在时，touch/cp/mv 三例仍然成功，别把功能一起改没了。
func TestWriteVerbsSucceedWithExistingParent(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("src", []byte("x")); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"touch a/b", "cp src a/dst", "mv src a/moved"} {
		exit, pairs, err := runOne(t, w, line)
		if err != nil || exit != 0 {
			t.Fatalf("%s: exit = %d, err = %v", line, exit, err)
		}
		if len(pairs) != 1 {
			t.Fatalf("%s: pairs = %v", line, pairs)
		}
	}
	if files, _ := w.List(); !reflect.DeepEqual(files, []string{"a/b", "a/dst", "a/moved"}) {
		t.Fatalf("list = %v", files)
	}
	if content, err := w.Read("a/dst"); err != nil || content != "x" {
		t.Fatalf("a/dst = %q, %v", content, err)
	}
}

// 先 mkdir -p，再往子目录写就成功。
func TestRedirectAfterMkdirP(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	script, err := ParseScript("mkdir -p a && echo x > a/b")
	if err != nil {
		t.Fatal(err)
	}
	mount := testMount()
	cwd := mount.Path()
	for _, atom := range script.Atoms {
		_, exit, _, next, err := Run(context.Background(), w, atom, cwd, mount)
		if err != nil {
			t.Fatalf("%s: %v", atom.Text, err)
		}
		if exit != 0 {
			t.Fatalf("%s: exit = %d", atom.Text, exit)
		}
		cwd = next
	}
	content, err := w.Read("a/b")
	if err != nil || content != "x\n" {
		t.Fatalf("a/b = %q, %v", content, err)
	}
}
