package bash

import (
	"context"
	osexec "os/exec"
	"runtime"
	"strings"
	"testing"

	"reassay/world"
)

func TestReplaceHostRootBackslash(t *testing.T) {
	const (
		root    = `C:\Users\x\proj`
		virtual = "/alice/proj"
	)
	cases := []struct {
		name  string
		text  string
		want  string
		noRaw bool
	}{
		{
			name:  "compile error",
			text:  `C:\Users\x\proj\a.go:3:1: undefined: y`,
			want:  "/alice/proj/a.go:3:1: undefined: y",
			noRaw: true,
		},
		{
			name:  "deep path",
			text:  `C:\Users\x\proj\src\main.go:10:2: undefined: z`,
			want:  "/alice/proj/src/main.go:10:2: undefined: z",
			noRaw: true,
		},
		{
			name:  "inside quotes (python traceback)",
			text:  `File "C:\Users\x\proj\app.py", line 3, in <module>`,
			want:  `File "/alice/proj/app.py", line 3, in <module>`,
			noRaw: true,
		},
		{
			name:  "inside parentheses",
			text:  `(C:\Users\x\proj)`,
			want:  "(/alice/proj)",
			noRaw: true,
		},
		{
			name:  "file URL",
			text:  `file:///C:/Users/x/proj/a.go`,
			want:  "file:///alice/proj/a.go",
			noRaw: true,
		},
		{
			name:  "different case (Windows path)",
			text:  `c:\USERS\X\Proj\a.go:3:1`,
			want:  "/alice/proj/a.go:3:1",
			noRaw: true,
		},
		{
			name:  "appears twice",
			text:  `C:\Users\x\proj\a.go: C:\Users\x\proj\b.go`,
			want:  "/alice/proj/a.go: /alice/proj/b.go",
			noRaw: true,
		},
		{
			name:  "JSON-escaped form",
			text:  `{"file":"C:\\Users\\x\\proj\\a.go"}`,
			want:  `{"file":"/alice/proj/a.go"}`,
			noRaw: true,
		},
		{
			name:  "bare root (cmd /c cd)",
			text:  `C:\Users\x\proj`,
			want:  "/alice/proj",
			noRaw: true,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			out := replaceHostRoot(test.text, root, virtual)
			if out != test.want {
				t.Fatalf("replaceHostRoot(%q) = %q, want %q", test.text, out, test.want)
			}
			if test.noRaw && strings.Contains(strings.ToLower(out), strings.ToLower(root)) {
				t.Fatalf("output still contains host root %q: %q", root, out)
			}
		})
	}
}

func TestReplaceHostRootSlash(t *testing.T) {
	const (
		root    = `C:/Users/x/proj`
		virtual = "/alice/proj"
	)
	text := `C:/Users/x/proj/a.go:3:1: undefined: y`
	want := "/alice/proj/a.go:3:1: undefined: y"
	out := replaceHostRoot(text, root, virtual)
	if out != want {
		t.Fatalf("replaceHostRoot(%q) = %q, want %q", text, out, want)
	}
	if strings.Contains(strings.ToLower(out), strings.ToLower(root)) {
		t.Fatalf("output still contains host root %q: %q", root, out)
	}
}

func TestReplaceHostRootBothSeparators(t *testing.T) {
	const virtual = "/alice/proj"
	root := `C:\Users\x\proj`
	text := root + `\a.go and C:/Users/x/proj/b.go`
	want := "/alice/proj/a.go and /alice/proj/b.go"
	out := replaceHostRoot(text, root, virtual)
	if out != want {
		t.Fatalf("replaceHostRoot = %q, want %q", out, want)
	}
}

func TestReplaceHostRootLeavesOtherTextAlone(t *testing.T) {
	const root = `C:\Users\x\proj`
	texts := []string{
		"",
		"hello world\n",
		`C:\other\path\a.go:1:1: nope`,
		`a\b\c and /a/b/c`,
		"multibyte: content outside the world root 🙂\n",
		`C:\Users\x\project-other\a.go`,
	}
	for _, text := range texts {
		out := replaceHostRoot(text, root, "/alice/proj")
		if text == `C:\Users\x\project-other\a.go` {
			if strings.Contains(out, root) {
				t.Fatalf("text matched by prefix still contains the host root: %q", out)
			}
			continue
		}
		if out != text {
			t.Fatalf("unrelated text was modified: %q -> %q", text, out)
		}
	}
}

func TestHideHostRootTextUsesWorldRootAndMount(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mount := testMount()
	for _, separator := range []string{`\`, "/"} {
		text := w.Root() + separator + "a.go:3:1: undefined: y"
		out := HideHostRootText(w, mount, text)
		if strings.Contains(out, w.Root()) {
			t.Fatalf("output still contains host root %q: %q", w.Root(), out)
		}
		if !strings.Contains(out, mount.Path()+"/a.go") {
			t.Fatalf("output does not contain virtual path %q: %q", mount.Path()+"/a.go", out)
		}
	}

	upper := strings.ToUpper(w.Root())
	out := HideHostRootText(w, mount, upper+`\a.go`)
	if strings.Contains(out, upper) {
		t.Fatalf("uppercase form was not replaced: %q", out)
	}
	if !strings.Contains(out, mount.Path()+"/a.go") {
		t.Fatalf("uppercase form was not replaced with a virtual path: %q", out)
	}

	plain := "nothing to hide here\n"
	if got := HideHostRootText(w, mount, plain); got != plain {
		t.Fatalf("unrelated text was modified: %q -> %q", plain, got)
	}
	if got := HideHostRootText(nil, mount, plain); got != plain {
		t.Fatalf("text must not change when w is nil: %q", got)
	}
	if got := HideHostRootText(w, Mount{}, plain); got != plain {
		t.Fatalf("text must not change when the mount is invalid: %q", got)
	}
}

func TestExternalOutputHidesHostRoot(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	args := cwdCommand()
	if len(args) == 0 {
		t.Skip("this environment has no external program that prints cwd (cmd/pwd)")
	}
	stubFingerprints(t, "SAME")

	text, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), args, nil)
	if err != nil {
		t.Skipf("cannot run %v: %v (%s)", args, err, text)
	}
	if exit != 0 {
		t.Skipf("%v exited with code %d: %s", args, exit, text)
	}
	if len(pairs) != 0 {
		t.Fatalf("printing cwd must not change the world, but produced %d instruction pairs", len(pairs))
	}
	if strings.Contains(text, w.Root()) {
		t.Fatalf("external program output leaked the host root %q: %q", w.Root(), text)
	}
	if !strings.Contains(text, testMount().Path()) {
		t.Skipf("the cwd printed by this environment is not the same form as the world root; cannot verify replacement: %q", text)
	}
}

func cwdCommand() []string {
	if runtime.GOOS == "windows" {
		if _, err := osexec.LookPath("cmd"); err == nil {
			return []string{"cmd", "/c", "cd"}
		}
		return nil
	}
	if _, err := osexec.LookPath("pwd"); err == nil {
		return []string{"pwd"}
	}
	return nil
}
