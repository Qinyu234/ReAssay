package world

import (
	"os"
	"path/filepath"
	"testing"
)

// writeState 直接往状态目录里写文件：测试要能绕开世界，模拟外部程序的手。
func writeState(t *testing.T, w *World, relative, content string) {
	t.Helper()
	path := filepath.Join(w.State(), filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fingerprintNow(t *testing.T, w *World) string {
	t.Helper()
	fingerprint, err := w.Fingerprint()
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	return fingerprint
}

// baselineState 让状态目录里有链、hidden、objects、pending 和嵌套目录，
// 后面每个用例只改其中一处。
func baselineState(t *testing.T, w *World) {
	t.Helper()
	writeState(t, w, "chain.jsonl", "{\"seq\":1,\"cmd\":\"echo hi\"}\n")
	writeState(t, w, "objects/aa/bb", "blob")
	writeState(t, w, "hidden/a.txt", "old bytes")
	writeState(t, w, "pending.json", "{}")
	writeState(t, w, "nested/deep/file.txt", "x")
}

// 什么都不做 → 指纹不变。两次扫描之间还夹一次目录列举，确认没有把
// mtime/枚举顺序之类的噪声算进去。
func TestFingerprintIsStable(t *testing.T) {
	w := tempWorld(t)
	baselineState(t, w)

	first := fingerprintNow(t, w)
	if _, err := w.List(); err != nil {
		t.Fatal(err)
	}
	second := fingerprintNow(t, w)
	if first != second {
		t.Fatalf("两次扫描不一致：%s != %s", first, second)
	}
}

// 读不到的状态目录必须报错，不能当成空指纹。
func TestFingerprintFailsWhenStateIsGone(t *testing.T) {
	w := tempWorld(t)
	if err := os.RemoveAll(w.State()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Fingerprint(); err == nil {
		t.Fatal("状态目录没了，Fingerprint 却成功了")
	}
}

// 空目录也进指纹：删掉一个空目录必须能发现。
func TestFingerprintSeesEmptyDirectory(t *testing.T) {
	w := tempWorld(t)
	baselineState(t, w)
	empty := filepath.Join(w.State(), "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	before := fingerprintNow(t, w)
	if err := os.Remove(empty); err != nil {
		t.Fatal(err)
	}
	if after := fingerprintNow(t, w); after == before {
		t.Fatal("删掉空目录之后指纹没变")
	}
}

// 空目录和空文件不能撞成同一个条目。
func TestFingerprintDistinguishesEmptyDirFromEmptyFile(t *testing.T) {
	w := tempWorld(t)
	path := filepath.Join(w.State(), "slot")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	asDir := fingerprintNow(t, w)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	asFile := fingerprintNow(t, w)
	if asDir == asFile {
		t.Fatal("空目录和空文件的指纹一样")
	}
}

func TestFingerprintChanges(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, w *World)
	}{
		{
			name: "改内容",
			mutate: func(t *testing.T, w *World) {
				writeState(t, w, "objects/aa/bb", "tampered")
			},
		},
		{
			name: "加文件",
			mutate: func(t *testing.T, w *World) {
				writeState(t, w, "objects/cc/dd", "new blob")
			},
		},
		{
			name: "删文件",
			mutate: func(t *testing.T, w *World) {
				if err := os.Remove(filepath.Join(w.State(), "hidden", "a.txt")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "改文件名大小写",
			mutate: func(t *testing.T, w *World) {
				from := filepath.Join(w.State(), "nested", "deep", "file.txt")
				to := filepath.Join(w.State(), "nested", "deep", "FILE.txt")
				if err := os.Rename(from, to); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "删链",
			mutate: func(t *testing.T, w *World) {
				if err := os.Remove(filepath.Join(w.State(), "chain.jsonl")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "删 pending 记号",
			mutate: func(t *testing.T, w *World) {
				if err := os.Remove(filepath.Join(w.State(), "pending.json")); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			w := tempWorld(t)
			baselineState(t, w)
			before := fingerprintNow(t, w)
			test.mutate(t, w)
			if after := fingerprintNow(t, w); after == before {
				t.Fatalf("%s 之后指纹没变", test.name)
			}
		})
	}
}

// 逐路径摘要用 `/` 归一化，路径本身大小写敏感。
func TestScanFingerprintPathsAreSlashNormalized(t *testing.T) {
	w := tempWorld(t)
	writeState(t, w, "hidden/deep/a.txt", "x")
	fingerprint, err := w.ScanFingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := fingerprint.Paths["hidden/deep/a.txt"]; !ok {
		t.Fatalf("路径没有按 / 归一化：%v", fingerprint.Paths)
	}
	if _, ok := fingerprint.Paths["hidden/deep/"]; !ok {
		t.Fatalf("目录条目没进指纹：%v", fingerprint.Paths)
	}
}
