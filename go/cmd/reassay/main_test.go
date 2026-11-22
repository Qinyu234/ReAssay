package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// 这个测试始终带 -no-browser：runContext 不会调用 shell.Open，因此不会启动
// 任何浏览器。浏览器参数的断言在 shell 包里用注入的 launch 做。

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

var listeningURL = regexp.MustCompile(`reassay listening on (http://[^\s]+)`)

func waitForURL(t *testing.T, out *syncBuffer) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if match := listeningURL.FindStringSubmatch(out.String()); match != nil {
			return match[1]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("10s 内没看到监听 URL，输出：%q", out.String())
	return ""
}

func startReassay(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	db := filepath.Join(t.TempDir(), "test.db")
	out := &syncBuffer{}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runContext(ctx, []string{
			"-no-browser",
			"-addr", "127.0.0.1:0",
			"-root", root,
			"-db", db,
		}, out)
	}()

	base := waitForURL(t, out)

	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("runContext：%v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("10s 内没停下来")
		}
	}
	t.Cleanup(stop)
	return base
}

func get(t *testing.T, url string) (*http.Response, []byte) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s：%v", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读 %s：%v", url, err)
	}
	return resp, body
}

func TestReassayServesEmbeddedUIWithoutBrowser(t *testing.T) {
	base := startReassay(t)

	for _, path := range []string{"/", "/index.html"} {
		resp, body := get(t, base+path)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d，想要 200", path, resp.StatusCode)
		}
		if !strings.Contains(strings.ToLower(string(body)), "<!doctype html>") {
			t.Fatalf("GET %s 不是 HTML：%.120s", path, body)
		}
	}

	resp, body := get(t, base+"/api/workspace")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/workspace = %d，想要 200：%s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q，想要 JSON", ct)
	}
	var workspace struct {
		Root string `json:"root"`
	}
	if err := json.Unmarshal(body, &workspace); err != nil {
		t.Fatalf("解析 workspace：%v（%s）", err, body)
	}
	if workspace.Root == "" {
		t.Fatalf("workspace.root 为空：%s", body)
	}
}
