package world

// 路径解析：世界里的每条路径都要过这一关。规则照 v1 的 FsWorkspace::resolve
// （.scratch/kernel-v1/src/fs_workspace.rs:285），并补上 Windows 上的三条缺口：
// 名字空间必须扁平、大小写敏感、无符号链接/联接（core/FILESYSTEM.md 第 9 节）。

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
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
	// ErrCaseCollision 表示请求的名字与磁盘上的项仅大小写不同。世界是大小写
	// 敏感的：两个不同 key 不能落到同一个文件上（SEMANTICS 9.1 / I3）。
	ErrCaseCollision = errors.New("path collides with an existing name that differs only by case")
)

// resolve 把世界相对路径变成绝对路径。
//
// createParents 为真时逐层建父目录；为假时父目录缺失就是 fs.ErrNotExist。
//
// 每个已存在的段都做三件事：Lstat（拒绝符号链接/目录联接）、和父目录的
// ReadDir 结果逐字节比对名字（大小写不同不能静默命中）。父目录的 ReadDir
// 结果按目录缓存（directoryNames），缓存条目只在目录 mtime 未变时复用，
// 所以批量读同一个目录里的 N 个文件只读一次目录，不是 N 次。
func (w *World) resolve(relative string, createParents bool) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || hasVolume(relative) ||
		strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return "", ErrInvalidPath
	}
	// 用 Split 而不是 FieldsFunc：连续 `/`（`a//b`）和尾随 `/`（`a/`）
	// 会产生空段。它们在 bash 里和 `a/b`、`a` 是同一个文件，却会是两个
	// 不同的链 key，I3（Path 单射）直接失效。显式拒绝，不静默折叠。
	parts := strings.Split(relative, "/")
	for _, part := range parts {
		if !validSegment(part) {
			return "", ErrInvalidPath
		}
	}

	current := w.root
	for index, part := range parts {
		last := index == len(parts)-1
		next := filepath.Join(current, part)

		info, err := os.Lstat(next)
		switch {
		case err == nil:
			// Lstat 在 Windows 上是大小写不敏感的：`case.txt` 会命中
			// `Case.txt`。这里再用父目录的真实名字逐字节核对，把它变回
			// 大小写敏感语义下的“不存在”。
			names, err := w.directoryNames(current)
			if err != nil {
				return "", err
			}
			exact, folded := names.lookup(part)
			if !exact {
				return "", caseCollision(part, folded)
			}
			if isLinkInfo(info) {
				// junction 在 Go 1.25/Windows 上 Lstat 是 ModeIrregular，
				// 不是 ModeSymlink；isLinkInfo 两种都拦。
				return "", linkError(part)
			}
			if last {
				if info.IsDir() || info.Mode().IsRegular() {
					return next, nil
				}
				return "", ErrNotRegular
			}
			if !info.IsDir() {
				return "", ErrInvalidPath
			}
			current = next

		case errors.Is(err, fs.ErrNotExist):
			// 这里的 err 是外层 Lstat 的那个（fs.ErrNotExist），下面
			// createParents=false 时要原样返回它。别用 := 把它遮掉：
			// 遮掉之后 `return "", err` 返回的是 directoryNames 的 nil，
			// 调用方拿到空路径而不是"父目录不存在"。
			names, nameErr := w.directoryNames(current)
			if nameErr != nil {
				return "", nameErr
			}
			exact, folded := names.lookup(part)
			if exact {
				// Lstat 与 ReadDir 之间被外部改动：拒绝，不猜。
				return "", fmt.Errorf("%w: %s appeared while resolving", fs.ErrNotExist, part)
			}
			if folded != "" {
				// 创建新名字会与已有项仅大小写不同：I3 的直接违反。
				return "", caseCollision(part, folded)
			}
			if last {
				return next, nil
			}
			if !createParents {
				return "", err
			}
			if err := os.Mkdir(next, 0o755); err != nil {
				return "", err
			}
			// 创建目录也是目录项改动；别让父目录的旧名单在后续解析里
			// 继续生效（Windows 的目录 mtime 可能来不及更新）。
			w.invalidateNames()
			current = next

		default:
			return "", err
		}
	}
	return current, nil
}

// cachedNames 是一个目录的真实条目名。有效性的锚是目录 mtime：Windows
// 增删/改名目录项都会更新它，所以写入后下一次解析自然会重读。tamper（改完
// 名字再把 mtime 设回去）不在这个缓存的防护范围内，那种攻击已经能直接改
// 世界字节，见 SEMANTICS 9 的 2.3。
type cachedNames struct {
	modTime time.Time
	exact   map[string]struct{}
	folded  map[string]string
}

// directoryNames 返回 dir 的真实子项名，按目录 mtime 缓存。
//
// 名字必须来自 ReadDir：os.Lstat 在 Windows 上不返回磁盘上的实际大小写
// （FileInfo.Name 复述请求的路径），只有目录枚举能给出逐字节真名。
func (w *World) directoryNames(dir string) (*cachedNames, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if isLinkInfo(info) {
		return nil, linkError(dir)
	}
	if !info.IsDir() {
		return nil, ErrInvalidPath
	}
	modTime := info.ModTime()

	w.nameMu.Lock()
	cached := w.names[dir]
	w.nameMu.Unlock()
	if cached != nil && cached.modTime.Equal(modTime) {
		return cached, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := &cachedNames{
		modTime: modTime,
		exact:   make(map[string]struct{}, len(entries)),
		folded:  make(map[string]string, len(entries)),
	}
	for _, entry := range entries {
		name := entry.Name()
		names.exact[name] = struct{}{}
		key := strings.ToLower(name)
		if _, ok := names.folded[key]; !ok {
			names.folded[key] = name
		}
	}
	// 读目录期间可能被改过：只有首尾 mtime 一致才把这份快照放进缓存，
	// 否则本次仍用（它来自一次真实 ReadDir），但下一次会重读。
	after, err := os.Lstat(dir)
	if err == nil && after.ModTime().Equal(modTime) {
		w.nameMu.Lock()
		w.names[dir] = names
		w.nameMu.Unlock()
	}
	return names, nil
}

// lookup 判断 name 是否逐字节存在于目录里；不存在时返回仅大小写不同的项。
func (c *cachedNames) lookup(name string) (exact bool, folded string) {
	if _, ok := c.exact[name]; ok {
		return true, name
	}
	if candidate, ok := c.folded[strings.ToLower(name)]; ok && strings.EqualFold(candidate, name) {
		return false, candidate
	}
	return false, ""
}

// invalidateNames 丢掉全部目录名缓存。完整 List、一次目录枚举、一次写操作
// 都是重新观察磁盘的边界，外部程序造成的改名不能跨过它们继续被信任。
func (w *World) invalidateNames() {
	w.nameMu.Lock()
	clear(w.names)
	w.nameMu.Unlock()
}

func caseCollision(requested, actual string) error {
	if actual == "" {
		actual = "<unknown>"
	}
	return fmt.Errorf("%w: %w: %q differs only by case from existing %q",
		fs.ErrNotExist, ErrCaseCollision, requested, actual)
}

func linkError(part string) error {
	return fmt.Errorf("%w: symlinks and junctions are outside the world: %q", ErrEscapes, part)
}

// isLinkMode 判断一个模式是不是链接：符号链接（Unix/Windows 文件链接）和
// 目录联接（Windows junction，Lstat 报 ModeIrregular）。
func isLinkMode(mode os.FileMode) bool {
	return mode&os.ModeSymlink != 0 || mode&os.ModeIrregular != 0
}

func isLinkInfo(info os.FileInfo) bool { return isLinkMode(info.Mode()) }

// ValidSegment 报告一个路径段在不在世界的命名规则里。cd 用它，好让
// 「什么算世界里的一层」只有一处定义。
func ValidSegment(part string) bool { return validSegment(part) }

// validSegment 是单个路径段的合法性。v1 允许 `.env` 这类密文名，这里不允
// 许：世界是工程的可见树，点开头的路径（.git/.env/.reassay）一律在世界之外。
// 这同时挡住了模型读 .env 里的 API key。
//
// Windows 的额外禁令都是为了「Path 单射」（I3）：
//   - `:`          NTFS 备用数据流 `f:stream`，diff 看不见；
//   - 尾随空格/句点 Windows 静默去掉，两个 key 会落到同一个文件；
//   - `foo~1.txt`  8.3 短名，等于给同一个文件起了第二个 key；
//   - NUL/控制字符 在 Win32 路径里会被截断或拒绝，解析结果不可预测；
//   - 非法 UTF-8  Windows 会替换成 U+FFFD，同样让两个 key 合并。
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
	if !utf8.ValidString(part) {
		return false
	}
	if strings.IndexFunc(part, unicode.IsControl) >= 0 {
		return false
	}
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return false
	}
	if looksLikeShortName(part) {
		return false
	}
	return !reservedName(part)
}

// looksLikeShortName 匹配 8.3 短名的形状 `^.*~\d+(\..*)?$`。
// 只在 `~` 后全是数字、且数字后是结尾或 `.` 时才算；名字中间带 `~`
// （`notes~draft.txt`）和 `~` 后跟非数字（`a~1b.txt`）都放行。
func looksLikeShortName(part string) bool {
	tilde := strings.LastIndexByte(part, '~')
	if tilde < 0 {
		return false
	}
	rest := part[tilde+1:]
	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits == 0 {
		return false
	}
	return digits == len(rest) || rest[digits] == '.'
}

// reservedName 是 Windows 保留设备名（CON/PRN/AUX/NUL/COM1..9/LPT1..9，
// 以及控制台设备 CONIN$/CONOUT$）。
func reservedName(name string) bool {
	upper := strings.ToUpper(name)
	stem, _, _ := strings.Cut(upper, ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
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
	if !info.Mode().IsRegular() || isLinkInfo(info) {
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
