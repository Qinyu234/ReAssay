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
		_, exit, _, _, err := Run(context.Background(), w, script.Atoms[0], "")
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
	cwd := ""
	for _, atom := range script.Atoms {
		_, exit, _, next, err := Run(context.Background(), w, atom, cwd)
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
