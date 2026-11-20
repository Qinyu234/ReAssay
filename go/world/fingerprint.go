package world

// 状态目录的指纹：.reassay/ 是可逆性的根，外部程序跑一趟之后必须能回答
// 「它有没有碰过这里」。答案不能靠信任，只能靠跑前跑后各算一次哈希。
//
// 覆盖 .reassay/ 下的全部内容：chain.jsonl、hidden/、objects/、pending.json、
// 子目录，以及空目录。读不到的文件直接报错，绝不跳过——跳过就等于给攻击者
// 留一个「改完让它读不到」的洞。

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// emptyDigest 是空内容的摘要。空目录也喂这个摘要，但路径带尾斜杠，
// 所以「空目录」和「空文件」不会撞成同一个条目。
var emptyDigest = func() string {
	sum := sha256.Sum256(nil)
	return hex.EncodeToString(sum[:])
}()

// StateFingerprint 是一次状态目录扫描的结果。
//
// Digest 是汇总值；Paths 是逐条目的摘要，只在需要说清「哪个文件变了」时用。
// 目录以 `/` 结尾，摘要恒为 emptyDigest。
type StateFingerprint struct {
	Digest string
	Paths  map[string]string
}

// Fingerprint 是状态目录的指纹：路径 + 内容的 sha256，按路径排序后汇总。
// 外部程序跑之前和跑之后各算一次，变了就说明它碰了可逆性的根。
func (w *World) Fingerprint() (string, error) {
	fingerprint, err := w.ScanFingerprint()
	if err != nil {
		return "", err
	}
	return fingerprint.Digest, nil
}

// ScanFingerprint 扫描状态目录，返回汇总指纹和逐路径摘要。
//
// 状态目录本身必须是真实目录：如果它被换成一个符号链接或目录联接，遍历会
// 悄悄走到别处，所以这里直接报错，不跟随。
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
			return nil // 根目录本身由上面的 Lstat 保证。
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
			// 目录条目也进指纹（尾斜杠区分文件和目录），这样删掉一个空目录、
			// 或把目录换成文件，都看得见。
			paths[relative+"/"] = emptyDigest
		case info.Mode().IsRegular():
			// 状态文件出现多个硬链接就说明字节同时挂在别处，外部程序可以在
			// 校验之后通过另一条链接改内容。状态目录里不该有这种东西。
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
			// 符号链接、Windows 目录联接（ModeIrregular）都不能出现在状态
			// 目录里：跟随它等于把指纹算到世界外。
			return fmt.Errorf("状态目录里出现链接或非常规文件 %s（%s）：拒绝跟随", relative, info.Mode())
		}
		return nil
	})
	if err != nil {
		return StateFingerprint{}, fmt.Errorf("扫描状态目录 %s: %w", StateDir, err)
	}
	return StateFingerprint{Digest: foldFingerprint(paths), Paths: paths}, nil
}

// Changed 返回和上一次扫描不同的路径（按路径排序）。只给错误报告用。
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

// foldFingerprint 按路径排序，把 relpath\0sha256\0 依次喂进 sha256。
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
