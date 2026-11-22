package world

import (
	"os"
	"path/filepath"
	"testing"
)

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

func baselineState(t *testing.T, w *World) {
	t.Helper()
	writeState(t, w, "chain.jsonl", "{\"seq\":1,\"cmd\":\"echo hi\"}\n")
	writeState(t, w, "objects/aa/bb", "blob")
	writeState(t, w, "hidden/a.txt", "old bytes")
	writeState(t, w, "pending.json", "{}")
	writeState(t, w, "nested/deep/file.txt", "x")
}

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

func TestFingerprintFailsWhenStateIsGone(t *testing.T) {
	w := tempWorld(t)
	if err := os.RemoveAll(w.State()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Fingerprint(); err == nil {
		t.Fatal("状态目录没了，Fingerprint 却成功了")
	}
}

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
