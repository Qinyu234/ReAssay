package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// The disk side of the fs module. It is the only place in the runtime that opens
// a directory, and the only place that knows a key is a file path.
//
//	snapshotTree  the directory -> what should be in history
//	writeChanges  a committed frame -> the directory
//
// The center calls both through Module, so it never learns either rule.

const maxWorldFile = 1 << 20

// fsModule is the first module and the only one compiled in: a directory tree.
type fsModule struct {
	Store *Store
	Root  string
}

func (m *fsModule) Name() string { return "fs" }

// Validate is the key rule for files. It lives here, not in the door, because
// "no absolute paths and no .." is a fact about this module's keys, not about
// instructions in general.
func (m *fsModule) Validate(key string) error { return checkWorldPath(key) }

func (m *fsModule) Snapshot() (map[string]string, error) {
	if m.Root == "" {
		return nil, fmt.Errorf("%w: no root is set", ErrNoImport)
	}
	return m.snapshotTree()
}

func (m *fsModule) Apply(changes []Change) (func(), error) {
	if m.Root == "" {
		return func() {}, nil
	}
	return m.writeChanges(changes)
}

// Digest hashes the module's own share of the table. Keys are sorted so the
// digest depends on content, never on map order; the module name is mixed in so
// two modules with equal keys cannot collide.
func (m *fsModule) Digest(files map[string]string) (string, error) {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	digest := sha256.New()
	fmt.Fprintf(digest, "reassay/module/%s/v1\n", m.Name())
	for _, key := range keys {
		fmt.Fprintf(digest, "%s=%s\n", key, files[key])
	}
	return hex.EncodeToString(digest.Sum(nil))[:16], nil
}

// fsDefault is the module a bare Server gets: no root, no disk, key rules only.
var fsDefault = &fsModule{}

// Run executes one shell command in the module's root and returns its combined
// output and exit code. It is the only place the runtime starts a process.
//
// bash -c, not bash -lc: a login shell reads the operator's profile, which makes
// the same instruction behave differently on two machines. The command itself can
// still source whatever it needs.
func (m *fsModule) Run(command string, timeout time.Duration) (string, int, error) {
	if m.Root == "" {
		return "", 0, fmt.Errorf("%w: no root to run in", ErrNoImport)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := osexec.CommandContext(ctx, shellPath(), "-c", command)
	cmd.Dir = m.Root
	// A killed shell can leave a child holding the pipe; WaitDelay stops the
	// wait from outliving the timeout by that child's whole runtime.
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		var exitErr *osexec.ExitError
		switch {
		case errors.As(err, &exitErr):
			code = exitErr.ExitCode()
		case ctx.Err() != nil:
			code = -1
		default:
			return string(out), -1, err
		}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), code, fmt.Errorf("timed out after %s", timeout)
	}
	// A shell that cannot start is an environment fact, not a command failure.
	// Saying which one it is saves an hour of reading a compiler that never ran.
	if code != 0 && strings.Contains(string(out), "fatal error") && strings.Contains(string(out), "msys") {
		return string(out), code, fmt.Errorf("the shell could not start (MSYS shared memory was refused); " +
			"start the server from a normal process, or set REASSAY_BASH to a shell that runs here")
	}
	return string(out), code, nil
}

// openFSModule opens a directory as a module. The directory rules live here, so
// the center can open a world without knowing it is one.
func openFSModule(store *Store, dir string) (*fsModule, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("world dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("world dir %q is not a directory", dir)
	}
	return &fsModule{Store: store, Root: dir}, nil
}

// readTextFile reports the bytes of one regular text file, or ok=false when the
// name is not something this module carries.
func readTextFile(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxWorldFile {
		return nil, false, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if strings.IndexByte(string(body), 0) >= 0 {
		return nil, false, nil
	}
	return body, true, nil
}

// snapshotTree walks the root and returns key -> blob for every text file that
// is addressable as a world key.
//
// Skipped, and for stated reasons: hidden names (the door refuses them, so a
// hidden file could never be read or written anyway), .gitignore matches, files
// over maxWorldFile, and anything that is not regular text. A skipped file is not
// an error: a project has binaries and build output, and refusing to start over
// them would make the runtime unusable.
func (m *fsModule) snapshotTree() (map[string]string, error) {
	if m.Root == "" {
		return nil, fmt.Errorf("%w: no root is set", ErrNoImport)
	}
	files := map[string]string{}
	var rules []ignoreRule
	err := filepath.WalkDir(m.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(m.Root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rules = append(rules, readIgnore(path, "")...)
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if ignored(rules, rel, true) {
				return fs.SkipDir
			}
			rules = append(rules, readIgnore(path, rel)...)
			return nil
		}
		if ignoredTree(rules, rel) || m.Validate(rel) != nil {
			return nil
		}
		return m.importFile(rel, path, files)
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// importFile puts one candidate file into the table, or leaves it out when it is
// not something the door could ever address.
func (m *fsModule) importFile(rel, path string, files map[string]string) error {
	body, ok, err := readTextFile(path)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	blob, err := m.Store.Put(body)
	if err != nil {
		return err
	}
	files[rel] = blob
	return nil
}

// writeChanges lands committed changes on disk and returns how to take them
// back. The undo is only used when the journal refuses the frame: the log is the
// authority, so a change it did not accept must not be left behind on disk.
func (m *fsModule) writeChanges(changes []Change) (func(), error) {
	done := make([]Change, 0, len(changes))
	rollback := func() {
		for i := len(done) - 1; i >= 0; i-- {
			_ = m.applyChange(done[i].Invert())
		}
	}
	for _, change := range changes {
		if err := m.checkUnchanged(change); err != nil {
			rollback()
			return nil, err
		}
		if err := m.applyChange(change); err != nil {
			rollback()
			return nil, err
		}
		done = append(done, change)
	}
	return rollback, nil
}

// checkUnchanged refuses to write over a file whose bytes are not the ones the
// frame says it is replacing. Without it, an edit made in an editor between two
// instructions would be silently overwritten by a runtime that never saw it:
// the runtime would be right about its own history and wrong about the disk.
func (m *fsModule) checkUnchanged(change Change) error {
	path, err := m.diskPath(change.Path)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(path)
	have := ""
	if err == nil {
		sum := sha256.Sum256(body)
		have = hex.EncodeToString(sum[:])
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if have != change.Before {
		return ConflictError{Path: change.Path, Want: change.Before, Have: have}
	}
	return nil
}

// applyChange makes one change true on disk. An empty After removes the name.
func (m *fsModule) applyChange(change Change) error {
	target, err := m.diskPath(change.Path)
	if err != nil {
		return err
	}
	if change.After == "" {
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", change.Path, err)
		}
		return nil
	}
	body, err := m.Store.Get(change.After)
	if err != nil {
		return fmt.Errorf("read blob for %s: %w", change.Path, err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	// Write beside the target and rename: a crash leaves either the old file or
	// the new one, never half of either. The temporary name is hidden, so a
	// concurrent walk cannot mistake it for world content.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".reassay-tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, target); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// diskPath turns a world key into a path under the root, refusing anything that
// would climb out of it. checkWorldPath already refuses traversal; this is the
// second check, because the root join is where a mistake would become a file
// written somewhere it was never meant to go.
func (m *fsModule) diskPath(key string) (string, error) {
	if err := checkWorldPath(key); err != nil {
		return "", err
	}
	target := filepath.Join(m.Root, filepath.FromSlash(key))
	rel, err := filepath.Rel(m.Root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%q resolves outside the world root", key)
	}
	return target, nil
}

// checkWorldPath refuses a key that could mean something outside the world. The
// rules are the module's, not the door's: any module names its own keys, and this
// one names files.
func checkWorldPath(key string) error {
	if key == "" {
		return fmt.Errorf("empty path")
	}
	if key == "." {
		return nil
	}
	if len(key) > maxWorldKey {
		return fmt.Errorf("%q is %d bytes, the limit is %d", key, len(key), maxWorldKey)
	}
	if strings.HasPrefix(key, "/") || strings.Contains(key, "\\") {
		return fmt.Errorf("%q is not a world key: no absolute paths and no backslashes", key)
	}
	for _, seg := range strings.Split(key, "/") {
		switch {
		case seg == "":
			return fmt.Errorf("%q is not a world key: empty segment", key)
		case seg == "." || seg == "..":
			return fmt.Errorf("%q is not a world key: %q is relative", key, seg)
		case strings.HasPrefix(seg, "."):
			return fmt.Errorf("%q is not a world key: %q is hidden", key, seg)
		case strings.ContainsAny(seg, ":\x00*?\"<>|"):
			return fmt.Errorf("%q is not a world key: %q holds a character that is not portable", key, seg)
		}
	}
	return nil
}

// diffWorlds lists what would have to change for have to become want.
func diffWorlds(have, want map[string]string) []Change {
	keys := make([]string, 0, len(have)+len(want))
	for key := range have {
		keys = append(keys, key)
	}
	for key := range want {
		if _, ok := have[key]; !ok {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	var changes []Change
	for _, key := range keys {
		if have[key] != want[key] {
			changes = append(changes, Change{Path: key, Before: have[key], After: want[key]})
		}
	}
	return changes
}

// shellPath is the bash this build runs commands with. On Windows the first
// "bash" on PATH is usually the WSL stub, which refuses to run without a
// distribution; Git Bash is what a Go toolchain on Windows already has. The
// environment variable wins so a machine with a different layout can say so.
var shellPath = sync.OnceValue(func() string {
	if custom := os.Getenv("REASSAY_BASH"); custom != "" {
		return custom
	}
	if runtime.GOOS == "windows" {
		for _, candidate := range []string{
			`C:\Program Files\Git\bin\bash.exe`,
			`C:\Program Files (x86)\Git\bin\bash.exe`,
		} {
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	return "bash"
})
