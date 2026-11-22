package world

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

var emptyDigest = func() string {
	sum := sha256.Sum256(nil)
	return hex.EncodeToString(sum[:])
}()

type StateFingerprint struct {
	Digest string
	Paths  map[string]string
}

func (w *World) Fingerprint() (string, error) {
	fingerprint, err := w.ScanFingerprint()
	if err != nil {
		return "", err
	}
	return fingerprint.Digest, nil
}

func (w *World) ScanFingerprint() (StateFingerprint, error) {
	info, err := os.Lstat(w.state)
	if err != nil {
		return StateFingerprint{}, fmt.Errorf("状态目录 %s: %w", StateDir, err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return StateFingerprint{}, fmt.Errorf("状态目录 %s 不是真实目录（%s）：可能被链接或文件替换了", StateDir, info.Mode())
	}

	paths := make(map[string]string)
	err = filepath.WalkDir(w.state, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == w.state {
			return nil
		}
		relative, err := filepath.Rel(w.state, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)

		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("读 %s: %w", relative, err)
		}
		switch {
		case info.IsDir():
			paths[relative+"/"] = emptyDigest
		case info.Mode().IsRegular():
			links, err := linkCount(path, info)
			if err != nil {
				return fmt.Errorf("读 %s 的链接数: %w", relative, err)
			}
			if links > 1 {
				return fmt.Errorf("状态文件 %s 有 %d 个硬链接：字节同时挂在世界外，无法保证指纹之后不被改写", relative, links)
			}
			bytes, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("读 %s: %w", relative, err)
			}
			sum := sha256.Sum256(bytes)
			paths[relative] = hex.EncodeToString(sum[:])
		default:
			return fmt.Errorf("状态目录里出现链接或非常规文件 %s（%s）：拒绝跟随", relative, info.Mode())
		}
		return nil
	})
	if err != nil {
		return StateFingerprint{}, fmt.Errorf("扫描状态目录 %s: %w", StateDir, err)
	}
	return StateFingerprint{Digest: foldFingerprint(paths), Paths: paths}, nil
}

func (f StateFingerprint) Changed(before StateFingerprint) []string {
	seen := make(map[string]bool)
	for path, digest := range f.Paths {
		if before.Paths[path] != digest {
			seen[path] = true
		}
	}
	for path := range before.Paths {
		if _, ok := f.Paths[path]; !ok {
			seen[path] = true
		}
	}
	changed := make([]string, 0, len(seen))
	for path := range seen {
		changed = append(changed, path)
	}
	sort.Strings(changed)
	return changed
}

func foldFingerprint(paths map[string]string) string {
	keys := make([]string, 0, len(paths))
	for path := range paths {
		keys = append(keys, path)
	}
	sort.Strings(keys)

	sum := sha256.New()
	for _, path := range keys {
		sum.Write([]byte(path))
		sum.Write([]byte{0})
		sum.Write([]byte(paths[path]))
		sum.Write([]byte{0})
	}
	return hex.EncodeToString(sum.Sum(nil))
}
