package world

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHostilePathsAreRejected(t *testing.T) {
	w := tempWorld(t)
	hostile := []struct {
		name string
		why  string
	}{
		{`a:b`, "NTFS alternate data stream"},
		{`a.txt:stream`, "NTFS alternate data stream"},
		{`dir/a.txt:$DATA`, "NTFS alternate data stream"},
		{`tail.`, "trailing dot is stripped by Windows"},
		{`tail `, "trailing space is stripped by Windows"},
		{`dir/tail.`, "trailing dot in a parent segment"},
		{`PROGRA~1`, "8.3 short name"},
		{`file~1.txt`, "8.3 short name with extension"},
		{`~1`, "8.3 short name with empty stem"},
		{`a~12.b`, "8.3 short name after Greedy prefix"},
		{"nul\x00byte", "NUL byte"},
		{"line\nbreak", "control character"},
		{"tab\there", "control character"},
		{"del\x7fbyte", "DEL control character"},
		{".env", "dot path is outside the world"},
		{`a/.git/config`, "dot path is outside the world"},
		{`a/../b`, "parent traversal"},
		{`a//b`, "empty segment aliases a/b under a different chain key"},
		{`a/`, "trailing slash aliases a under a different chain key"},
		{`a//`, "empty trailing segments"},
		{`a///b`, "empty segments"},
		{`/abs.txt`, "absolute path"},
		{`C:/abs.txt`, "drive-qualified path"},
		{`C:relative.txt`, "drive-relative path"},
		{`\\?\C:\abs.txt`, "Win32 device namespace"},
		{`a\\b`, "backslash separator"},
		{"bad\xffutf8", "invalid UTF-8 folds to U+FFFD on Windows"},
		{`CON`, "reserved device name"},
		{`con.txt`, "reserved device name with extension"},
		{`CONIN$`, "console device name"},
		{`dir/CONOUT$.log`, "console device name with extension"},
	}
	for _, tc := range hostile {
		t.Run(tc.name, func(t *testing.T) {
			if err := w.WriteBytes(tc.name, []byte("pwn")); !errors.Is(err, ErrInvalidPath) {
				t.Fatalf("WriteBytes(%q) = %v, want ErrInvalidPath (%s)", tc.name, err, tc.why)
			}
		})
	}
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("hostile paths leaked into the world: %v", files)
	}
}

func TestSuspiciousButLegalPathsAreAccepted(t *testing.T) {
	w := tempWorld(t)
	legal := []string{
		`notes~draft.txt`,
		`a~1b.txt`,
		`dir~/file.txt`,
		`my file.txt`,
		`space .txt`,
		`中文文件.txt`,
		`文件~报告.md`,
		`foo..bar`,
		`100%~done.txt`,
		`~leading-tilde`,
		`version~2-final`,
		`dir with space/f`,
	}
	for _, name := range legal {
		if err := w.WriteBytes(name, []byte("ok:"+name)); err != nil {
			t.Errorf("WriteBytes(%q) = %v, want success", name, err)
			continue
		}
		got, err := w.Read(name)
		if err != nil {
			t.Errorf("Read(%q) = %v, want success", name, err)
			continue
		}
		if got != "ok:"+name {
			t.Errorf("Read(%q) = %q", name, got)
		}
	}
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != len(legal) {
		t.Fatalf("list has %d files, want %d: %v", len(files), len(legal), files)
	}
}

func TestCaseMismatchIsRejected(t *testing.T) {
	w := tempWorld(t)
	if !caseInsensitiveFS(t, w.Root()) {
		t.Skip("filesystem is case-sensitive; case-collision attack does not apply")
	}
	if err := w.WriteBytes("Case/A.txt", []byte("original")); err != nil {
		t.Fatal(err)
	}

	if _, err := w.Read("case/A.txt"); !errors.Is(err, fs.ErrNotExist) || !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("Read(case/A.txt) = %v, want ErrNotExist + ErrCaseCollision", err)
	}
	if _, err := w.Read("Case/a.txt"); !errors.Is(err, fs.ErrNotExist) || !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("Read(Case/a.txt) = %v, want ErrNotExist + ErrCaseCollision", err)
	}
	if ok, err := w.ExistsFile("case/A.txt"); err != nil || ok {
		t.Fatalf("ExistsFile(case/A.txt) = %v, %v; want false, nil", ok, err)
	}

	if err := w.WriteBytes("case/A.txt", []byte("pwn")); !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("WriteBytes(case/A.txt) = %v, want ErrCaseCollision", err)
	}
	if err := w.WriteBytes("case/new.txt", []byte("pwn")); !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("WriteBytes(case/new.txt) = %v, want ErrCaseCollision", err)
	}
	if err := w.CreateDir("case"); !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("CreateDir(case) = %v, want ErrCaseCollision", err)
	}
	if exactEntry(t, w.Root(), "case") {
		t.Fatal("a second directory differing only by case was created")
	}
	if got, err := w.Read("Case/A.txt"); err != nil || got != "original" {
		t.Fatalf("Read(Case/A.txt) = %q, %v", got, err)
	}
	if err := w.WriteBytes("Case/B.txt", []byte("b")); err != nil {
		t.Fatalf("WriteBytes(Case/B.txt): %v", err)
	}
	if err := w.CreateDir("Case/Sub"); err != nil {
		t.Fatalf("CreateDir(Case/Sub): %v", err)
	}
	if err := w.Rename("Case/B.txt", "Case/C.txt"); err != nil {
		t.Fatalf("Rename exact case: %v", err)
	}
}

func caseInsensitiveFS(t *testing.T, root string) bool {
	t.Helper()
	const probe = "ReAssayCaseProbe"
	if err := os.WriteFile(filepath.Join(root, probe), []byte("x"), 0o644); err != nil {
		t.Fatalf("write case probe: %v", err)
	}
	defer os.Remove(filepath.Join(root, probe))
	_, err := os.Lstat(filepath.Join(root, strings.ToLower(probe)))
	return err == nil
}

func exactEntry(t *testing.T, dir, name string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir %s: %v", dir, err)
	}
	for _, entry := range entries {
		if entry.Name() == name {
			return true
		}
	}
	return false
}

func TestJunctionAndSymlinkAreRejectedEverywhere(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("junctions are a Windows feature")
	}
	w := tempWorld(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(w.Root(), "link")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
		t.Skipf("cannot create junction: %v: %s", err, out)
	}
	defer os.Remove(link)

	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if !isLinkInfo(info) {
		t.Fatalf("junction mode %v not recognized as a link", info.Mode())
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Logf("verified: os.Lstat(junction).Mode() = %v (ModeIrregular, not ModeSymlink)", info.Mode())
	}

	if _, err := w.Read("link/secret.txt"); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Read through junction = %v, want ErrEscapes", err)
	}
	if _, err := w.Read("link"); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Read(junction itself) = %v, want ErrEscapes", err)
	}
	if err := w.WriteBytes("link/evil.txt", []byte("pwn")); !errors.Is(err, ErrEscapes) {
		t.Fatalf("WriteBytes through junction = %v, want ErrEscapes", err)
	}
	if _, err := os.Lstat(filepath.Join(outside, "evil.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("write escaped through junction: %v", err)
	}
	if ok, err := w.ExistsFile("link/secret.txt"); ok || !errors.Is(err, ErrEscapes) {
		t.Fatalf("ExistsFile through junction = %v, %v", ok, err)
	}

	files, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name == "link" || strings.HasPrefix(name, "link/") {
			t.Fatalf("junction leaked into List: %v", files)
		}
	}
	entries, err := w.ListDir("")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		if strings.Contains(name, "link") {
			t.Fatalf("junction leaked into ListDir: %v", entries)
		}
	}

	stateRoot := t.TempDir()
	stateLink := filepath.Join(stateRoot, StateDir)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", stateLink, outside).CombinedOutput(); err != nil {
		t.Skipf("cannot create state junction: %v: %s", err, out)
	}
	defer os.Remove(stateLink)
	if _, err := Open(stateRoot); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Open with junction %s = %v, want ErrEscapes", StateDir, err)
	}
	hiddenRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(hiddenRoot, StateDir), 0o755); err != nil {
		t.Fatal(err)
	}
	hiddenLink := filepath.Join(hiddenRoot, StateDir, "hidden")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", hiddenLink, outside).CombinedOutput(); err != nil {
		t.Skipf("cannot create hidden junction: %v: %s", err, out)
	}
	defer os.Remove(hiddenLink)
	if _, err := Open(hiddenRoot); !errors.Is(err, ErrEscapes) {
		t.Fatalf("Open with junction %s/hidden = %v, want ErrEscapes", StateDir, err)
	}

	target := filepath.Join(outside, "secret.txt")
	fileLink := filepath.Join(w.Root(), "file-link.txt")
	if out, err := exec.Command("cmd", "/c", "mklink", fileLink, target).CombinedOutput(); err == nil {
		defer os.Remove(fileLink)
		if _, err := w.Read("file-link.txt"); !errors.Is(err, ErrEscapes) {
			t.Fatalf("Read(file symlink) = %v, want ErrEscapes", err)
		}
		files, err := w.List()
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			if name == "file-link.txt" {
				t.Fatalf("file symlink leaked into List: %v", files)
			}
		}
	} else {
		t.Logf("file symlink not created (expected without developer mode/admin): %s", out)
	}
}

func legacyResolve(w *World, relative string) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || hasVolume(relative) ||
		strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return "", ErrInvalidPath
	}
	parts := strings.FieldsFunc(relative, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return "", ErrInvalidPath
	}
	for _, part := range parts {
		if !validSegment(part) {
			return "", ErrInvalidPath
		}
	}
	current := w.root
	for _, part := range parts[:len(parts)-1] {
		next := filepath.Join(current, part)
		info, err := os.Lstat(next)
		switch {
		case err == nil:
			if !info.IsDir() {
				return "", ErrInvalidPath
			}
		case errors.Is(err, fs.ErrNotExist):
			return "", err
		default:
			return "", err
		}
		current = next
	}
	resolved, err := filepath.EvalSymlinks(current)
	if err != nil {
		return "", err
	}
	if resolved != w.root && !strings.HasPrefix(resolved, w.root+string(filepath.Separator)) {
		return "", ErrEscapes
	}
	return filepath.Join(resolved, parts[len(parts)-1]), nil
}

func benchmarkWorld(b *testing.B) *World {
	b.Helper()
	w, err := Open(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	if err := w.WriteBytes("dir/sub/file.txt", []byte("x")); err != nil {
		b.Fatal(err)
	}
	return w
}

func BenchmarkResolveCaseCheck(b *testing.B) {
	w := benchmarkWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := w.resolve("dir/sub/file.txt", false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkResolveColdCaseCheck(b *testing.B) {
	w := benchmarkWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.invalidateNames()
		if _, err := w.resolve("dir/sub/file.txt", false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkResolveLegacy(b *testing.B) {
	w := benchmarkWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := legacyResolve(w, "dir/sub/file.txt"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadDirParent(b *testing.B) {
	w := benchmarkWorld(b)
	dir := filepath.Join(w.Root(), "dir", "sub")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := os.ReadDir(dir); err != nil {
			b.Fatal(err)
		}
	}
}
