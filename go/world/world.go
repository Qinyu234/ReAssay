package world

// 世界：真实目录 + 隐藏集 + 前像对象库。
//
// 照 v1 的 FsWorkspace。`rm` 不是打标记，而是把字节**搬出**世界（改名到
// 隐藏集）；留着字节的目录不是空目录，`rm f; rmdir d` 会失败——那是 bash
// 里再普通不过的两步。
//
// 与 v1 的差别：隐藏集放在世界根之下的 .reassay/hidden。v1 要求它在子树
// 之外；这里世界是真实工程目录，放不到外面。等价性由「点前缀路径不在世界
// 里」保证：隐藏集既列不出来，也解析不到。

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// StateDir 是状态目录名：世界根之下、世界之外。
const StateDir = ".reassay"

// World 是一个可逆世界。
type World struct {
	root    string // 世界根（绝对路径、已解符号链接）
	state   string // <root>/.reassay
	hidden  string // <root>/.reassay/hidden
	objects *objectStore

	// 目录名缓存：路径解析要逐字节核对名字，不能让每个文件都重读一遍
	// 父目录。条目只在目录 mtime 未变时复用（见 path.go directoryNames）。
	nameMu sync.Mutex
	names  map[string]*cachedNames
}

// Open 打开世界。根不存在就建。
func Open(root string) (*World, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	canonical, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	state := filepath.Join(canonical, StateDir)
	// 状态目录是撤销的根：它若被预置成符号链接/目录联接，MkdirAll 会
	// 跟着走到世界外，之后 hidden/ 的字节读写就都不在世界里了。
	if err := requireRealDir(state); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	w := &World{
		root:    canonical,
		state:   state,
		hidden:  filepath.Join(canonical, StateDir, "hidden"),
		objects: openObjects(filepath.Join(canonical, StateDir)),
		names:   make(map[string]*cachedNames),
	}
	if err := os.MkdirAll(w.hidden, 0o755); err != nil {
		return nil, err
	}
	if err := requireRealDir(w.hidden); err != nil {
		return nil, err
	}
	return w, nil
}

// requireRealDir 要求 path 是真实目录，不是符号链接/目录联接。
func requireRealDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if isLinkInfo(info) || !info.IsDir() {
		return fmt.Errorf("%w: %s must be a real directory, not a link", ErrEscapes, path)
	}
	return nil
}

// Root 是世界根。
func (w *World) Root() string { return w.root }

// State 是状态目录。
func (w *World) State() string { return w.state }

// IsHidden 判断路径是否被删除（在隐藏集里）。
func (w *World) IsHidden(relative string) bool {
	_, err := os.Lstat(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	return err == nil
}

// Hide 是 `rm`：把字节搬进隐藏集（世界之外），文件名在世界里消失。
func (w *World) Hide(relative string) error {
	defer w.invalidateNames()
	source, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	marker := filepath.Join(w.hidden, filepath.FromSlash(relative))
	if err := checkRegular(source); err != nil {
		// 已经不在世界里：再撤一次是恒等。
		if errors.Is(err, fs.ErrNotExist) && w.IsHidden(relative) {
			return nil
		}
		return err
	}
	// 隐藏集按路径存，一个路径只有一份。同一个路径之后被重新写出来时，标记
	// 必须清掉（否则世界与链分家），被清的字节就只有对象库还记着了。所以删
	// 之前先把字节存一份内容寻址的：撤销时按摘要取，不依赖标记还在。
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if _, err := w.objects.put(content); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
		return err
	}
	if err := os.Rename(source, marker); err != nil {
		// 跨卷/被占用：复制过去再把原文件删掉，语义不变。
		if err := copyFile(source, marker); err != nil {
			return err
		}
		return os.Remove(source)
	}
	return nil
}

// Blob 按摘要取回对象库里的字节；摘要不合格或不存在时 ok 为 false。
func (w *World) Blob(digest []byte) ([]byte, bool, error) {
	return w.objects.get(hex.EncodeToString(digest))
}

// resolveUnderExistingParent 解析一个「最后一段可以不存在」的路径，并要求它
// 之前的每一层父目录都已存在。
//
// 就是 resolve(relative, false)：父目录缺失时它返回 fs.ErrNotExist（path.go
// 里那个把外层 err 遮蔽成 nil 的 bug 已修）。留这层名字是因为调用点要表达的
// 是"父目录必须已经在"这条前置，而不是"别建目录"这个实现细节。
func (w *World) resolveUnderExistingParent(relative string) (string, error) {
	return w.resolve(relative, false)
}

// Unhide 撤销不可见：把字节搬回世界。
//
// 父目录必须已经存在：撤销一条 `rm` 不该顺手建目录，否则建出来的目录不入链，
// 撤销后仍留在世界上。父目录确实缺了，说明链上的 mkdir 逆元没先跑，这里不能补。
func (w *World) Unhide(relative string) error {
	defer w.invalidateNames()
	target, err := w.resolveUnderExistingParent(relative)
	if err != nil {
		return err
	}
	marker := filepath.Join(w.hidden, filepath.FromSlash(relative))
	if err := os.Rename(marker, target); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // 没有标记＝本来就在世界里。
		}
		if err := copyFile(marker, target); err != nil {
			return err
		}
		return os.Remove(marker)
	}
	return nil
}

// clearHiddenMarker 在世界重新获得某个路径时清掉旧标记。
//
// 删除＝搬进隐藏集；搬进去的字节属于上一个文件。同一个路径再被写出来就是
// 新文件，标记若留着，read/list 会继续把它当已删除，世界与链分家。
//
// 清标记并不丢字节：Hide 已经把那份字节放进对象库了，撤销 rm 时按 Op.Pre
// 里的摘要取回来（见 KindRmUndo）。
func (w *World) clearHiddenMarker(relative string) error {
	err := os.Remove(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Read 读一个文件（必须是 utf-8）。
func (w *World) Read(relative string) (string, error) {
	bytes, err := w.ReadBytes(relative)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// ReadBytes 读一个文件的字节。
func (w *World) ReadBytes(relative string) ([]byte, error) {
	if w.IsHidden(relative) {
		return nil, ErrNotVisible
	}
	path, err := w.resolve(relative, false)
	if err != nil {
		return nil, err
	}
	if err := checkRegular(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// WriteBytes 写一个文件。父目录按需建。
func (w *World) WriteBytes(relative string, content []byte) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, true)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// 先清标记再写：写出去的是新文件，不再属于隐藏集里的旧字节。
	if err := w.clearHiddenMarker(relative); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

// Remove 真删一个文件（只在没有逆元的路径上用，如撤销「本来不存在」的写）。
func (w *World) Remove(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil {
		return err
	}
	return os.Remove(path)
}

// Rename 是 `mv`：改名，O(1)，不读不写字节。
func (w *World) Rename(src, dst string) error {
	defer w.invalidateNames()
	from, err := w.resolve(src, false)
	if err != nil {
		return err
	}
	// 目标父目录必须已存在：bash 的 `mv` 不替目标建目录。若在这里逐层建出来，
	// 那些目录不在指令链里，撤销只搬回文件，目录却留在世界上。
	to, err := w.resolveUnderExistingParent(dst)
	if err != nil {
		return err
	}
	if err := checkRegular(from); err != nil {
		return err
	}
	if _, err := os.Lstat(to); err == nil {
		return errors.New("move destination already present")
	}
	if err := w.clearHiddenMarker(dst); err != nil {
		return err
	}
	return os.Rename(from, to)
}

// CreateDir 是 `mkdir`。已存在同名为错；父目录不存在也报错（无 -p）。
func (w *World) CreateDir(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		// 仅大小写不同的同名目录不能被当成“父目录不存在”再建一次：
		// 那样会造出两个 key，I3 就假了。
		if errors.Is(err, ErrCaseCollision) {
			return err
		}
		if errors.Is(err, fs.ErrNotExist) {
			return mkdirParentError(relative)
		}
		return err
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return mkdirParentError(relative)
		}
		return err
	}
	return nil
}

// RemoveDir 是 `rmdir`：只删空目录。
//
// 必须先确认它是目录。os.Remove 对普通文件一样成功，而逆元是按「目录」算的
// （fs.mkdir），于是 `rmdir f.txt` 会静默删掉文件、撤销时在原地建出一个空
// 目录——错误内容，不是错误报告。
func (w *World) RemoveDir(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("rmdir %s: Not a directory", relative)
	}
	return os.Remove(path)
}

// IsDir 判断路径是不是目录。
func (w *World) IsDir(relative string) (bool, error) {
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

// ExistsFile 判断路径是不是世界内可见的普通文件。
func (w *World) ExistsFile(relative string) (bool, error) {
	if w.IsHidden(relative) {
		return false, nil
	}
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	_, err = os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := checkRegular(path); err != nil {
		return false, err
	}
	return true, nil
}

// ListDir 列出一个目录的直接子项：文件按名、目录带尾斜杠、已排序。
// 点开头的名字不在世界里，所以看不到；目录缺席返回空。
func (w *World) ListDir(relative string) ([]string, error) {
	// 目录枚举本身是重新观察磁盘，旧名字缓存到此为止。
	w.invalidateNames()
	dir := w.root
	if relative != "" {
		path, err := w.resolve(relative, false)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil, nil
			}
			return nil, err
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return nil, nil
		}
		dir = path
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		// 符号链接/目录联接不是世界的成员：它们既不能列出来，也不能在
		// resolve 时被跟随。这里跳过，保证名字表与真实条目一一对应。
		if isLinkMode(entry.Type()) {
			continue
		}
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

// List 列出世界里全部可见文件（世界相对路径、`/` 分隔、已排序）。
func (w *World) List() ([]string, error) {
	// 外部程序可能刚改过目录；一次完整遍历是“重新相信磁盘”的时刻，
	// 顺手丢掉旧的名字缓存，别让缓存跨过一次外部观察。
	w.invalidateNames()
	var out []string
	err := w.collect(w.root, &out)
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func (w *World) collect(dir string, out *[]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		// 点开头的路径不在世界里（.git/.env/.reassay）。这条规则同时保证
		// 隐藏集和状态目录看不见。
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		// 符号链接与目录联接（Windows junction，Lstat 报 ModeIrregular）
		// 不进 List/Obs：Path 与文件必须一一对应，不能有一条通往世界外
		// 或同一字节的别名路径。
		if isLinkInfo(info) {
			continue
		}
		relative, err := filepath.Rel(w.root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if info.IsDir() {
			if err := w.collect(path, out); err != nil {
				return err
			}
			continue
		}
		if !info.Mode().IsRegular() || w.IsHidden(relative) {
			continue
		}
		*out = append(*out, relative)
	}
	return nil
}

// snapshot 是当前可见世界的全部内容。
func (w *World) snapshot() (map[string][]byte, error) {
	files, err := w.List()
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(files))
	for _, relative := range files {
		bytes, err := w.ReadBytes(relative)
		if err != nil {
			return nil, err
		}
		out[relative] = bytes
	}
	return out, nil
}

func copyFile(from, to string) error {
	bytes, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, bytes, 0o644)
}
