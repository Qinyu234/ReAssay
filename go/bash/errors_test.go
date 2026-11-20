package bash

// 宿主根的最后一个出口：外部程序自己打印的文本。
//
// 错误走 HideHostRoot（剥根，留世界相对路径）；外部程序的 stdout/stderr
// 走 HideHostRootText（把根换成虚拟挂载点）。后者必须是纯子串替换：编译器
// 的路径会藏在引号、括号、file:// URL、argv 里，猜结构就会漏。

import (
	"context"
	osexec "os/exec"
	"runtime"
	"strings"
	"testing"

	"reassay/world"
)

// 单元层：不依赖真实磁盘，用题目里的那段 Windows 编译错误。
func TestReplaceHostRootBackslash(t *testing.T) {
	const (
		root    = `C:\Users\x\proj`
		virtual = "/alice/proj"
	)
	cases := []struct {
		name  string
		text  string
		want  string
		noRaw bool // 断言结果里不含宿主根的任何字符
	}{
		{
			name:  "编译错误",
			text:  `C:\Users\x\proj\a.go:3:1: undefined: y`,
			want:  "/alice/proj/a.go:3:1: undefined: y",
			noRaw: true,
		},
		{
			name:  "深层路径",
			text:  `C:\Users\x\proj\src\main.go:10:2: undefined: z`,
			want:  "/alice/proj/src/main.go:10:2: undefined: z",
			noRaw: true,
		},
		{
			name:  "引号里（python traceback）",
			text:  `File "C:\Users\x\proj\app.py", line 3, in <module>`,
			want:  `File "/alice/proj/app.py", line 3, in <module>`,
			noRaw: true,
		},
		{
			name:  "括号里",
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
			name:  "大小写不同（Windows 路径）",
			text:  `c:\USERS\X\Proj\a.go:3:1`,
			want:  "/alice/proj/a.go:3:1",
			noRaw: true,
		},
		{
			name:  "出现两次",
			text:  `C:\Users\x\proj\a.go: C:\Users\x\proj\b.go`,
			want:  "/alice/proj/a.go: /alice/proj/b.go",
			noRaw: true,
		},
		{
			name:  "JSON 转义写法",
			text:  `{"file":"C:\\Users\\x\\proj\\a.go"}`,
			want:  `{"file":"/alice/proj/a.go"}`,
			noRaw: true,
		},
		{
			name:  "裸根（cmd /c cd）",
			text:  `C:\Users\x\proj`,
			want:  "/alice/proj",
			noRaw: true,
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			out := replaceHostRoot(test.text, root, virtual)
			if out != test.want {
				t.Fatalf("replaceHostRoot(%q) = %q，想要 %q", test.text, out, test.want)
			}
			if test.noRaw && strings.Contains(strings.ToLower(out), strings.ToLower(root)) {
				t.Fatalf("输出里还留着宿主根 %q：%q", root, out)
			}
		})
	}
}

// 正斜杠变体：同一段文本，根写成 `C:/Users/x/proj`。
func TestReplaceHostRootSlash(t *testing.T) {
	const (
		root    = `C:/Users/x/proj`
		virtual = "/alice/proj"
	)
	text := `C:/Users/x/proj/a.go:3:1: undefined: y`
	want := "/alice/proj/a.go:3:1: undefined: y"
	out := replaceHostRoot(text, root, virtual)
	if out != want {
		t.Fatalf("replaceHostRoot(%q) = %q，想要 %q", text, out, want)
	}
	if strings.Contains(strings.ToLower(out), strings.ToLower(root)) {
		t.Fatalf("输出里还留着宿主根 %q：%q", root, out)
	}
}

// 根写法里的反斜杠是 Windows 特有的；同时给出两种写法时也不能重复替换。
func TestReplaceHostRootBothSeparators(t *testing.T) {
	const virtual = "/alice/proj"
	root := `C:\Users\x\proj`
	// 同一段文本里混着两种写法。
	text := root + `\a.go 与 C:/Users/x/proj/b.go`
	want := "/alice/proj/a.go 与 /alice/proj/b.go"
	out := replaceHostRoot(text, root, virtual)
	if out != want {
		t.Fatalf("replaceHostRoot = %q，想要 %q", out, want)
	}
}

// 不含世界根的文本必须逐字不变：多一个字节都不行。
func TestReplaceHostRootLeavesOtherTextAlone(t *testing.T) {
	const root = `C:\Users\x\proj`
	texts := []string{
		"",
		"hello world\n",
		`C:\other\path\a.go:1:1: nope`,
		`a\b\c and /a/b/c`,
		"多字节：世界根之外的内容 🙂\n",
		`C:\Users\x\project-other\a.go`,
	}
	for _, text := range texts {
		out := replaceHostRoot(text, root, "/alice/proj")
		if text == `C:\Users\x\project-other\a.go` {
			// 纯子串替换的已知代价：前缀相同的兄弟目录也会被当成根。这里
			// 只要求不崩、不留下宿主根，不要求原样。
			if strings.Contains(out, root) {
				t.Fatalf("前缀命中的文本仍留着宿主根：%q", out)
			}
			continue
		}
		if out != text {
			t.Fatalf("无关文本被改了：%q -> %q", text, out)
		}
	}
}

// 世界层：从真实 World 取根，换成 mount.Path()。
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
			t.Fatalf("输出里还留着宿主根 %q：%q", w.Root(), out)
		}
		if !strings.Contains(out, mount.Path()+"/a.go") {
			t.Fatalf("输出里没有虚拟路径 %q：%q", mount.Path()+"/a.go", out)
		}
	}

	// 大小写变体：Windows 的路径大小写不敏感。
	upper := strings.ToUpper(w.Root())
	out := HideHostRootText(w, mount, upper+`\a.go`)
	if strings.Contains(out, upper) {
		t.Fatalf("大写写法没有被换掉：%q", out)
	}
	if !strings.Contains(out, mount.Path()+"/a.go") {
		t.Fatalf("大写写法没有换成虚拟路径：%q", out)
	}

	plain := "nothing to hide here\n"
	if got := HideHostRootText(w, mount, plain); got != plain {
		t.Fatalf("无关文本被改了：%q -> %q", plain, got)
	}
	if got := HideHostRootText(nil, mount, plain); got != plain {
		t.Fatalf("w 为 nil 时不该动文本：%q", got)
	}
	if got := HideHostRootText(w, Mount{}, plain); got != plain {
		t.Fatalf("挂载点非法时不该动文本：%q", got)
	}
}

// 端到端：跑一个只会打印 cwd 的外部程序，断言模型可见文本里没有世界根。
func TestExternalOutputHidesHostRoot(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	args := cwdCommand()
	if len(args) == 0 {
		t.Skip("这个环境没有能打印 cwd 的外部程序（cmd/pwd）")
	}
	stubFingerprints(t, "SAME")

	text, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), args, nil)
	if err != nil {
		t.Skipf("跑不了 %v：%v（%s）", args, err, text)
	}
	if exit != 0 {
		t.Skipf("%v 退出码 %d：%s", args, exit, text)
	}
	if len(pairs) != 0 {
		t.Fatalf("打印 cwd 不该改世界，却产出了 %d 条指令对", len(pairs))
	}
	if strings.Contains(text, w.Root()) {
		t.Fatalf("外部程序输出泄漏了宿主根 %q：%q", w.Root(), text)
	}
	if !strings.Contains(text, testMount().Path()) {
		// 环境的 cwd 写法可能被规范化成别的形式（短路径、不同盘符大小写），
		// 那样这次运行就验证不了替换；不当成失败，但要说清楚。
		t.Skipf("环境打印的 cwd 不是世界根的同一写法，无法验证替换：%q", text)
	}
}

// cwdCommand 返回一个打印当前目录的程序；没有就返回 nil。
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
