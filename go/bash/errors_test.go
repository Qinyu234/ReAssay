package bash

import (
	"strings"
	"testing"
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
	}{{name: "compile error", text: `C:\Users\x\proj\a.go:3:1: undefined: y`,
		want: "/alice/proj/a.go:3:1: undefined: y", noRaw: true},
		{name: "deep path", text: `C:\Users\x\proj\src\main.go:10:2: undefined: z`,
			want: "/alice/proj/src/main.go:10:2: undefined: z", noRaw: true},
		{name: "inside quotes (python traceback)",
			text:  `File "C:\Users\x\proj\app.py", line 3, in <module>`,
			want:  `File "/alice/proj/app.py", line 3, in <module>`,
			noRaw: true}, {name: "inside parentheses", text: `(C:\Users\x\proj)`,
			want: "(/alice/proj)", noRaw: true}, {name: "file URL",
			text: `file:///C:/Users/x/proj/a.go`, want: "file:///alice/proj/a.go",
			noRaw: true}, {name: "different case (Windows path)",
			text: `c:\USERS\X\Proj\a.go:3:1`, want: "/alice/proj/a.go:3:1",
			noRaw: true}, {name: "appears twice",
			text: `C:\Users\x\proj\a.go: C:\Users\x\proj\b.go`,
			want: "/alice/proj/a.go: /alice/proj/b.go", noRaw: true},
		{name: "JSON-escaped form", text: `{"file":"C:\\Users\\x\\proj\\a.go"}`,
			want: `{"file":"/alice/proj/a.go"}`, noRaw: true},
		{name: "bare root (cmd /c cd)", text: `C:\Users\x\proj`, want: "/alice/proj", noRaw: true}}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			(&reassayLit6aac1974Capture{v0: root, v1: virtual, v2: test}).reassayLit6aac1974(t)
		},
		)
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
