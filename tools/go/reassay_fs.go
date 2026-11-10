package reassay

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Command struct {
	Kind      string
	Path      string
	Src       string
	Dst       string
	FromLine  uint64
	ToLine    uint64
	After     uint64
	Content   []byte
}

type Workspace struct {
	root  string
	state string
}

func NewWorkspace(root string) (*Workspace, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	state := filepath.Join(filepath.Dir(abs), filepath.Base(abs)+".reassay")
	if err := os.MkdirAll(state, 0o755); err != nil {
		return nil, err
	}
	return &Workspace{root: abs, state: state}, nil
}

func (w *Workspace) resolve(rel string) (string, error) {
	if rel == "" || filepath.IsAbs(rel) {
		return "", fmt.Errorf("invalid subtree path")
	}
	parts := strings.Split(strings.ReplaceAll(rel, "\\", "/"), "/")
	for _, part := range parts {
		if part == "." || part == ".." || part == "" {
			return "", fmt.Errorf("invalid subtree path")
		}
		stem := strings.ToUpper(strings.Split(part, ".")[0])
		if reserved(stem) || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return "", fmt.Errorf("invalid subtree path")
		}
	}
	target := filepath.Join(append([]string{w.root}, parts...)...)
	if target == w.root || !strings.HasPrefix(target, w.root+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes subtree")
	}
	return target, nil
}

func reserved(stem string) bool {
	if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" {
		return true
	}
	if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) {
		if stem[3] >= '1' && stem[3] <= '9' {
			return true
		}
	}
	return false
}

func (w *Workspace) ReadBytes(rel string) ([]byte, error) {
	target, err := w.resolve(rel)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(target)
}

func (w *Workspace) ExistsFile(rel string) bool {
	target, err := w.resolve(rel)
	if err != nil {
		return false
	}
	info, err := os.Stat(target)
	return err == nil && !info.IsDir()
}

func (w *Workspace) WriteBytes(rel string, content []byte) error {
	target, err := w.resolve(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, content, 0o644)
}

func (w *Workspace) Remove(rel string) error {
	target, err := w.resolve(rel)
	if err != nil {
		return err
	}
	return os.Remove(target)
}

func (w *Workspace) Snapshot() (map[string][]byte, error) {
	world := map[string][]byte{}
	err := filepath.Walk(w.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(w.root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		world[filepath.ToSlash(rel)] = data
		return nil
	})
	return world, err
}

func (w *Workspace) objectPath(rel string) string {
	key := strings.ReplaceAll(strings.ReplaceAll(rel, "/", "__"), "\\", "__")
	return filepath.Join(w.state, "objects", key)
}

func (w *Workspace) retain(rel string, content []byte) error {
	path := w.objectPath(rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func (w *Workspace) recall(rel string) ([]byte, error) {
	path := w.objectPath(rel)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return data, err
}

func (w *Workspace) release(rel string) error {
	err := os.Remove(w.objectPath(rel))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (w *Workspace) Read(rel string) (string, error) {
	data, err := w.ReadBytes(rel)
	if err != nil {
		return "", err
	}
	return string(data), err
}

func (w *Workspace) Write(rel string, content []byte) error {
	return w.WriteBytes(rel, content)
}

func (w *Workspace) Append(rel string, content []byte) error {
	prior, err := w.ReadBytes(rel)
	if err != nil {
		return err
	}
	return w.WriteBytes(rel, append(prior, content...))
}

func (w *Workspace) Edit(rel string, from, to uint64, content []byte) error {
	prior, err := w.Read(rel)
	if err != nil {
		return err
	}
	lines := strings.Split(prior, "\n")
	if from < 1 || from > to || int(to) > len(lines) {
		return fmt.Errorf("edit range out of bounds")
	}
	replacement := strings.Split(string(content), "\n")
	next := append(append([]string{}, lines[:from-1]...), replacement...)
	next = append(next, lines[to:]...)
	return w.WriteBytes(rel, []byte(strings.Join(next, "\n")))
}

func (w *Workspace) Insert(rel string, after uint64, content []byte) error {
	prior, err := w.Read(rel)
	if err != nil {
		return err
	}
	lines := strings.Split(prior, "\n")
	if int(after) > len(lines) {
		return fmt.Errorf("insert anchor out of bounds")
	}
	insertion := strings.Split(string(content), "\n")
	next := append(append([]string{}, lines[:after]...), insertion...)
	next = append(next, lines[after:]...)
	return w.WriteBytes(rel, []byte(strings.Join(next, "\n")))
}

func (w *Workspace) DeletePath(rel string) error {
	prior, err := w.ReadBytes(rel)
	if err != nil {
		return err
	}
	if err := w.retain(rel, prior); err != nil {
		return err
	}
	return w.Remove(rel)
}

func (w *Workspace) RestorePath(rel string) error {
	if w.ExistsFile(rel) {
		return fmt.Errorf("restore target already present")
	}
	recalled, err := w.recall(rel)
	if err != nil {
		return err
	}
	if recalled == nil {
		return fmt.Errorf("no retained bytes for restore")
	}
	if err := w.WriteBytes(rel, recalled); err != nil {
		return err
	}
	return w.release(rel)
}

func (w *Workspace) CopyPath(src, dst string) error {
	data, err := w.ReadBytes(src)
	if err != nil {
		return err
	}
	return w.WriteBytes(dst, data)
}

func (w *Workspace) MovePath(src, dst string) error {
	if w.ExistsFile(dst) {
		return fmt.Errorf("move destination already present")
	}
	data, err := w.ReadBytes(src)
	if err != nil {
		return err
	}
	if err := w.WriteBytes(dst, data); err != nil {
		return err
	}
	return w.Remove(src)
}

func (w *Workspace) ListDir(rel string) ([]string, error) {
	target, err := w.resolve(rel)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out, nil
}

func (w *Workspace) StatPath(rel string) (map[string]interface{}, error) {
	target, err := w.resolve(rel)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"path": rel, "is_file": !info.IsDir(), "size": info.Size()}, nil
}

func (w *Workspace) StatBlob(rel string) (map[string]interface{}, error) {
	target, err := w.resolve(rel)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	return map[string]interface{}{"path": rel, "size": len(data), "sha256": hex.EncodeToString(sum[:])}, nil
}

func Inverse(w *Workspace, c Command) (Command, error) {
	switch c.Kind {
	case "write":
		if w.ExistsFile(c.Path) {
			data, err := w.ReadBytes(c.Path)
			return Command{Kind: "write", Path: c.Path, Content: data}, err
		}
		return Command{Kind: "delete_path", Path: c.Path}, nil
	case "edit", "insert", "append":
		data, err := w.ReadBytes(c.Path)
		return Command{Kind: "write", Path: c.Path, Content: data}, err
	case "delete_path":
		if _, err := w.ReadBytes(c.Path); err != nil {
			return Command{}, err
		}
		return Command{Kind: "restore_path", Path: c.Path}, nil
	case "restore_path":
		return Command{Kind: "delete_path", Path: c.Path}, nil
	case "copy_path":
		if w.ExistsFile(c.Dst) {
			data, err := w.ReadBytes(c.Dst)
			return Command{Kind: "write", Path: c.Dst, Content: data}, err
		}
		return Command{Kind: "delete_path", Path: c.Dst}, nil
	case "move_path":
		return Command{Kind: "move_path", Src: c.Dst, Dst: c.Src}, nil
	default:
		return Command{}, fmt.Errorf("cannot invert observation")
	}
}

func Apply(w *Workspace, c Command) error {
	switch c.Kind {
	case "write":
		return w.Write(c.Path, c.Content)
	case "append":
		return w.Append(c.Path, c.Content)
	case "edit":
		return w.Edit(c.Path, c.FromLine, c.ToLine, c.Content)
	case "insert":
		return w.Insert(c.Path, c.After, c.Content)
	case "delete_path":
		return w.DeletePath(c.Path)
	case "restore_path":
		return w.RestorePath(c.Path)
	case "copy_path":
		return w.CopyPath(c.Src, c.Dst)
	case "move_path":
		return w.MovePath(c.Src, c.Dst)
	default:
		return fmt.Errorf("cannot apply observation")
	}
}

var _ = io.Discard
