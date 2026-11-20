package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withRoot 把项目根指到临时目录，会话就落在它下面。
func withRoot(t *testing.T) string {
	t.Helper()
	old := projectRoot
	projectRoot = t.TempDir()
	t.Cleanup(func() { projectRoot = old })
	return projectRoot
}

// 会话名不能带路径：否则一个名字就能写到任意地方去。
func TestSessionNameIsConstrained(t *testing.T) {
	withRoot(t)
	for _, bad := range []string{"", "..", ".", "a/b", `a\b`, "c:d"} {
		if _, err := sessionPath(bad); err == nil {
			t.Fatalf("会话名 %q 被接受了", bad)
		}
	}
	if _, err := sessionPath("work"); err != nil {
		t.Fatal(err)
	}
}

// 新会话不是错误：文件不存在就是空的。
func TestMissingSessionIsEmpty(t *testing.T) {
	withRoot(t)
	path, err := sessionPath("new")
	if err != nil {
		t.Fatal(err)
	}
	sys, msgs, err := loadSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if sys != "" || len(msgs) != 0 {
		t.Fatalf("不存在的会话应当是空的：%q %v", sys, msgs)
	}
}

// 追加之后读回来要一模一样，包括多行内容。
func TestSessionRoundTrip(t *testing.T) {
	withRoot(t)
	path, err := sessionPath("work")
	if err != nil {
		t.Fatal(err)
	}
	if err := appendTurns(path,
		turn{Role: "system", Content: "你是助手"},
		turn{Role: "user", Content: "第一问\n第二行"},
		turn{Role: "assistant", Content: "答"}); err != nil {
		t.Fatal(err)
	}

	sys, msgs, err := loadSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if sys != "你是助手" {
		t.Fatalf("system = %q", sys)
	}
	if len(msgs) != 2 || msgs[0].Text != "第一问\n第二行" || msgs[1].Role != "assistant" {
		t.Fatalf("历史读错了：%+v", msgs)
	}
}

// 文件确实是一行一条，能直接看、直接删最后几行。
func TestSessionFileIsLinePerMessage(t *testing.T) {
	withRoot(t)
	path, err := sessionPath("work")
	if err != nil {
		t.Fatal(err)
	}
	// 内容里有换行和引号，也不能破坏一行一条。
	if err := appendTurns(path, turn{Role: "user", Content: "引号\" 和 \n 换行"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "\n"); n != 1 {
		t.Fatalf("一条消息应当占一行，得到 %d 个换行：%s", n, b)
	}
}

// 文件坏了要报错，不能把垃圾当成历史发出去。
func TestBrokenSessionIsReported(t *testing.T) {
	root := withRoot(t)
	dir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "bad.jsonl")
	if err := os.WriteFile(path, []byte("这不是 json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadSession(path); err == nil {
		t.Fatal("坏行被忽略了")
	}
}

// role 只认那三个。
func TestUnknownRoleIsReported(t *testing.T) {
	root := withRoot(t)
	dir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "x.jsonl")
	if err := os.WriteFile(path, []byte(`{"role":"tool","content":"x"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadSession(path); err == nil {
		t.Fatal("未知 role 被接受了")
	}
}
