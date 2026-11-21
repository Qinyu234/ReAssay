package world

// baseline 是对账的起点：它必须能原子写、能区分「没有」和「坏了」，并且
// 错误文案里不能漏出宿主绝对路径——读它的可能是 HTTP 层。

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadBaselineMissing(t *testing.T) {
	w := tempWorld(t)
	snap, at, ok, err := w.LoadBaseline()
	if err != nil {
		t.Fatalf("没有 baseline 不是错误：%v", err)
	}
	if snap != nil || at != 0 || ok {
		t.Fatalf("缺失时 = (%v, %d, %v)，想要 (nil, 0, false)", snap, at, ok)
	}
}

func TestSaveBaselineRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("README.md", []byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("dir/a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	captured, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	at, err := w.SaveBaseline(captured)
	if err != nil {
		t.Fatalf("SaveBaseline: %v", err)
	}
	if at <= 0 {
		t.Fatalf("time = %d，想要正的 Unix 毫秒", at)
	}
	raw, err := os.ReadFile(filepath.Join(w.State(), "baseline.json"))
	if err != nil {
		t.Fatalf("baseline.json 不存在：%v", err)
	}
	// 形状必须是 {"time":...,"files":{...}}：文件名与字段都小写。
	if !strings.Contains(string(raw), `"files"`) || strings.Contains(string(raw), `"Files"`) {
		t.Fatalf("baseline.json 字段名不对：%s", raw)
	}

	snap, loadedAt, ok, err := w.LoadBaseline()
	if err != nil {
		t.Fatalf("LoadBaseline: %v", err)
	}
	if !ok {
		t.Fatal("刚写下的 baseline 读回来却不存在")
	}
	if loadedAt != at {
		t.Errorf("time = %d，想要 %d", loadedAt, at)
	}
	if !reflect.DeepEqual(snap.Files, captured.Files) {
		t.Errorf("files = %v，想要 %v", snap.Files, captured.Files)
	}
	if got := snap.Files["README.md"]; len(got) != 64 {
		t.Errorf("README.md digest = %q，想要 64 位 hex", got)
	}
}

func TestLoadBaselineBadJSON(t *testing.T) {
	w := tempWorld(t)
	path := filepath.Join(w.State(), "baseline.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, _, err := w.LoadBaseline()
	if err == nil {
		t.Fatal("坏 JSON 必须报错，不能假装没有 baseline")
	}
	if !strings.Contains(err.Error(), "baseline.json 解析失败") {
		t.Fatalf("错误文案 = %q，缺少「baseline.json 解析失败」", err)
	}
	// 宿主路径不进错误：HTTP 层只该说文件坏了，不该说盘在哪。
	for _, leak := range []string{w.Root(), filepath.ToSlash(w.Root()), w.State()} {
		if leak != "" && strings.Contains(err.Error(), leak) {
			t.Fatalf("错误文案泄露了宿主路径 %q：%v", leak, err)
		}
	}
}
