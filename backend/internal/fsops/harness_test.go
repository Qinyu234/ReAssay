package fsops

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func newTestOps(t *testing.T) (*Ops, *fakeGate, *fakeRoot, *fakeBlobs, string) {
	t.Helper()
	base := t.TempDir()
	log := &callLog{}
	gate := newFakeGate(log)
	root := newFakeRoot(base, log)
	blobs := newFakeBlobs()
	ops, err := New(Options{
		Root:    root,
		Gate:    gate,
		Guard:   fakeGuard{},
		Blobs:   blobs,
		Clock:   fixedClock{},
		Entropy: &fixedEntropy{},
	}, TestCallLog(log))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return ops, gate, root, blobs, base
}

func writeFile(t *testing.T, base, rel, content string) {
	t.Helper()
	full := filepath.Join(base, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func mkdirAll(t *testing.T, base, rel string) {
	t.Helper()
	full := filepath.Join(base, filepath.FromSlash(rel))
	if err := os.MkdirAll(full, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
}

func fixturePath(base, rel string) string {
	return filepath.Join(base, filepath.FromSlash(rel))
}

func isWindows() bool { return runtime.GOOS == "windows" }

func symlinkAt(base, target, link string) error {
	return os.Symlink(target, filepath.Join(base, filepath.FromSlash(link)))
}

func readFileAt(t *testing.T, base, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func existsAt(base, rel string) bool {
	_, err := os.Lstat(filepath.Join(base, filepath.FromSlash(rel)))
	return err == nil
}

func snapshotTree(t *testing.T, base string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(base, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			out[rel+"/"] = ""
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	return out
}

func diffTrees(want, got map[string]string) []string {
	var out []string
	for k, v := range want {
		gv, ok := got[k]
		if !ok {
			out = append(out, "missing: "+k)
			continue
		}
		if gv != v {
			out = append(out, "content differs: "+k)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			out = append(out, "unexpected: "+k)
		}
	}
	return out
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Unix(0, 0).UTC() }

type fixedEntropy struct {
	mu sync.Mutex
	n  uint64
}

func (e *fixedEntropy) Read(b []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.n++
	for i := range b {
		b[i] = byte(e.n + uint64(i))
	}
	return nil
}

func gateBeforeBytes(t *testing.T, log *callLog) {
	t.Helper()
	for _, entry := range log.snapshot() {
		if entry.kind != callRootOpen {
			continue
		}
		gateIdx := log.indexOf(callGateRead, entry.path)
		writeIdx := log.indexOf(callGateWrite, entry.path)
		if gateIdx < 0 && writeIdx < 0 {
			t.Errorf("path %q reached Root with no Gate call first (log: %v)",
				entry.path, log.snapshot())
			continue
		}
		first := math.MaxInt
		if gateIdx >= 0 {
			first = gateIdx
		}
		if writeIdx >= 0 && writeIdx < first {
			first = writeIdx
		}
		if first > log.indexOf(callRootOpen, entry.path) {
			t.Errorf("path %q: Root call preceded the Gate call", entry.path)
		}
	}
}

func noHazardReachedRoot(t *testing.T, log *callLog) {
	t.Helper()
	for _, entry := range log.snapshot() {
		if entry.kind != callRootOpen || entry.path == mountRoot {
			continue
		}
		if kind := classifyHazard(entry.path); kind != hazardNone {
			t.Errorf("hazard path %q (%s) reached Root", entry.path, kind)
		}
	}
}
