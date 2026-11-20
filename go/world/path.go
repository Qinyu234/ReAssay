package world

// 路径解析：世界里的每条路径都要过这一关。规则照 v1 的 FsWorkspace::resolve
// （.scratch/kernel-v1/src/fs_workspace.rs:285），只改了两处，见下面的注释。

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrInvalidPath 表示路径不在世界里（绝对路径、`.`/`..`、点段、保留名…）。
	ErrInvalidPath = errors.New("invalid subtree path")
	// ErrEscapes 表示路径逃出了世界根（符号链接、联接）。
	ErrEscapes = errors.New("path escapes subtree")
	// ErrNotRegular 表示目标不是世界内的普通文件（符号链接、硬链接、目录）。
	ErrNotRegular = errors.New("target is not a subtree-regular file")
	// ErrNotVisible 表示路径被删除（在隐藏集里）。
	ErrNotVisible = errors.New("path is not visible")
)

// resolve 把世界相对路径变成绝对路径。
//
// createParents 为真时逐层建父目录；为假时父目录缺失就是 fs.ErrNotExist。
func (w *World) resolve(relative string, createParents bool) (string, error) {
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
			if !createParents {
				return "", err
			}
			if err := os.Mkdir(next, 0o755); err != nil {
				return "", err
			}
		default:
			return "", err
		}
		current = next
	}

	// 只解析一次父路径（不是每层一次）：任何一层是符号链接，最终目标都会
	// 落到 root 之外，这里一次就看得出来。
	resolved, err := filepath.EvalSymlinks(current)
	if err != nil {
		return "", err
	}
	if resolved != w.root && !strings.HasPrefix(resolved, w.root+string(filepath.Separator)) {
		return "", ErrEscapes
	}
	return filepath.Join(resolved, parts[len(parts)-1]), nil
}

// ValidSegment 报告一个路径段在不在世界的命名规则里。cd 用它，好让
// 「什么算世界里的一层」只有一处定义。
func ValidSegment(part string) bool { return validSegment(part) }

// validSegment 是单个路径段的合法性。v1 允许 `.env` 这类密文名，这里不允
// 许：世界是工程的可见树，点开头的路径（.git/.env/.reassay）一律在世界之外。
// 这同时挡住了模型读 .env 里的 API key。
func validSegment(part string) bool {
	if part == "" || part == "." || part == ".." {
		return false
	}
	if strings.HasPrefix(part, ".") {
		return false
	}
	if strings.ContainsAny(part, `\/:`) {
		return false
	}
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return false
	}
	return !reservedName(part)
}

// reservedName 是 Windows 保留设备名（CON/PRN/AUX/NUL/COM1..9/LPT1..9）。
func reservedName(name string) bool {
	upper := strings.ToUpper(name)
	stem, _, _ := strings.Cut(upper, ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(stem) == 4 {
		prefix := stem[:3]
		if (prefix == "COM" || prefix == "LPT") && stem[3] >= '1' && stem[3] <= '9' {
			return true
		}
	}
	return false
}

func hasVolume(path string) bool {
	return len(path) >= 2 && path[1] == ':'
}

// checkRegular 要求目标是世界内的普通文件：不是符号链接、不是目录、没有
// 第二个硬链接（有就说明字节可能同时属于世界外的某个名字）。
func checkRegular(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return ErrNotRegular
	}
	links, err := linkCount(path, info)
	if err != nil {
		return err
	}
	if links > 1 {
		return ErrNotRegular
	}
	return nil
}

// mkdirParentError 给 mkdir 用的 bash 一致措辞。
func mkdirParentError(relative string) error {
	return fmt.Errorf("mkdir: %s: parent directory missing (bash needs mkdir -p)", relative)
}
