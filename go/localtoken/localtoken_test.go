package localtoken_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"reassay/localtoken"
)

func TestEnsureCreatesAndReuses(t *testing.T) {
	root := t.TempDir()
	first, err := localtoken.Ensure(root)
	if err != nil {
		t.Fatalf("生成令牌：%v", err)
	}
	if len(first) != 64 {
		t.Fatalf("令牌长度 %d，期望 64 位 hex", len(first))
	}
	info, err := os.Stat(filepath.Join(root, "token"))
	if err != nil {
		t.Fatalf("看令牌文件：%v", err)
	}
	// 0600 只在 Unix 上是真的：Windows 的权限位是摆设（Mode 报 0666，实际由
	// ACL 决定），所以断言要按平台分开，而不是假装它跨平台成立。
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("令牌权限 %o，期望只有属主可读写", info.Mode().Perm())
	}

	// 重启复用：已经配好的调用方不该因为重启而失效。
	second, err := localtoken.Ensure(root)
	if err != nil {
		t.Fatalf("再取令牌：%v", err)
	}
	if second != first {
		t.Fatalf("重启换了令牌：%s → %s", first, second)
	}
}

func TestEnsureRegeneratesWhenEmpty(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "token"), []byte("  \n"), 0o600); err != nil {
		t.Fatalf("造空令牌：%v", err)
	}
	token, err := localtoken.Ensure(root)
	if err != nil {
		t.Fatalf("生成令牌：%v", err)
	}
	if strings.TrimSpace(token) == "" {
		t.Fatal("空文件也被当成令牌了")
	}
}

func TestCheck(t *testing.T) {
	token := "abc123"
	cases := []struct {
		header string
		want   bool
	}{
		{"Bearer abc123", true},
		{"Bearer  abc123 ", true}, // 前后空白容忍
		{"Bearer abc124", false},
		{"Bearer ", false},
		{"abc123", false},
		{"bearer abc123", false}, // 大小写是协议的一部分
		{"", false},
	}
	for _, c := range cases {
		request := httptest.NewRequest("GET", "/", nil)
		if c.header != "" {
			request.Header.Set("Authorization", c.header)
		}
		if got := localtoken.Check(request, token); got != c.want {
			t.Fatalf("Check(%q) = %v，期望 %v", c.header, got, c.want)
		}
	}
}
