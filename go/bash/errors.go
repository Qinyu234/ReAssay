package bash

// 宿主路径的出口只有一处：错误文本。
//
// world 建立在真实磁盘上，它的错误来自 os，天然带 `C:\...\世界根\...`。
// 按 N1/N4，agent 的可见面里不该出现宿主根：错误消息记世界相对路径，
// 所以在 bash 边界统一把根剥掉。errors.Is/As 仍然透传，调用方判断 ENOENT
// 不受影响。

import (
	"sort"
	"strings"

	"reassay/world"
)

// HideHostRoot 把错误文本里的世界根剥掉，留下世界相对路径。
//
// 只改显示，不改错误链：包装后的 err 仍然 Unwrap 到原错误。root 为空或
// 错误文本里没有宿主路径时原样返回，不做无谓的包装。
func HideHostRoot(err error, root string) error {
	if err == nil || root == "" || !strings.Contains(err.Error(), root) {
		return err
	}
	return hiddenPathError{err: err, root: root}
}

type hiddenPathError struct {
	err  error
	root string
}

func (e hiddenPathError) Error() string {
	text := e.err.Error()
	// 连根带它后面的分隔符一起去掉；剩下的就是世界相对路径。
	text = strings.ReplaceAll(text, e.root+`\`, "")
	text = strings.ReplaceAll(text, e.root+"/", "")
	text = strings.ReplaceAll(text, e.root, "")
	// 世界相对路径统一用 `/`：文本里的 `\` 只可能来自刚被剥掉的宿主路径。
	return strings.ReplaceAll(text, `\`, "/")
}

func (e hiddenPathError) Unwrap() error { return e.err }

// HideHostRootWorld 是给调用方少写一点：直接从世界里取根。
func HideHostRootWorld(w *world.World, err error) error {
	if w == nil {
		return err
	}
	return HideHostRoot(err, w.Root())
}

// HideHostRootText 把自由文本里的宿主世界根替换成虚拟挂载点。
//
// 与 HideHostRoot 的分工：错误文本要露出**世界相对路径**（链里记的就是它），
// 而外部程序的输出要露出**虚拟绝对路径**。编译器的 `C:\…\proj\a.go:3:1`
// 换成 `/alice/proj/a.go:3:1`，模型才在自己的坐标系里读到它。直接删根会
// 得到 `a.go:3:1` 这样的相对路径，语义就错了——它会被当成相对 cwd。
//
// 纯子串替换，不写正则：根可能出现在引号、括号、`file://` URL、argv 里，
// 猜结构只会漏。变体按长度从长到短试（带分隔符的比裸根长，双反斜杠转义
// 写法比单反斜杠长），避免父形态先被替掉、把子形态切坏。比较是 ASCII
// 大小写不敏感的（Windows 路径）。根之后紧跟的路径正文里的 `\` 顺手改成
// `/`；其余字节一个不动。
func HideHostRootText(w *world.World, mount Mount, text string) string {
	if w == nil || text == "" || !mount.Valid() {
		return text
	}
	return replaceHostRoot(text, w.Root(), mount.Path())
}

// hostRootPattern 是世界根的一种写法。
type hostRootPattern struct {
	// text 是要在文本里找的宿主写法。
	text string
	// escaped 表示 text 是 JSON/日志里的转义写法：分隔符是两个反斜杠。
	escaped bool
}

// replaceHostRoot 是 HideHostRootText 的本体：把 text 里的 root 换成 virtual。
func replaceHostRoot(text, root, virtual string) string {
	if root == "" || text == "" {
		return text
	}
	patterns := hostRootPatterns(root)

	var b strings.Builder
	last := 0
	for index := 0; index < len(text); {
		pattern, matched := matchHostRoot(text[index:], patterns)
		if !matched {
			index++
			continue
		}
		b.WriteString(text[last:index])
		// 根前面紧挨着 `/`（`file:///C:/…` 的第三根斜杠）时，虚拟路径的
		// 前导 `/` 会和它重成四根；URL 的 authority 是空的，`file://` +
		// `/alice/proj` 才是对的。只挪这一根斜杠，不做别的结构判断。
		if index > 0 && text[index-1] == '/' && strings.HasPrefix(virtual, "/") {
			b.WriteString(virtual[1:])
		} else {
			b.WriteString(virtual)
		}
		index += len(pattern.text)
		// 根后面的那个分隔符已经被模式吃掉；补一个 `/`，让路径接得上。
		if strings.HasSuffix(pattern.text, `\`) || strings.HasSuffix(pattern.text, "/") {
			b.WriteString("/")
		}
		// 紧跟根之后的路径正文：反斜杠统一成 `/`，遇到 : " ' 空白等技术
		// 字符就停。只在根后面这一小段里做，不碰文本的其余部分。
		start := index
		for index < len(text) && isHostPathByte(text[index]) {
			index++
		}
		if index > start {
			tail := text[start:index]
			if pattern.escaped {
				tail = strings.ReplaceAll(tail, `\\`, "/")
			} else {
				tail = strings.ReplaceAll(tail, `\`, "/")
			}
			b.WriteString(tail)
		}
		last = index
	}
	if last == 0 {
		return text
	}
	b.WriteString(text[last:])
	return b.String()
}

// hostRootPatterns 列出世界根的全部写法，长的在前。
func hostRootPatterns(root string) []hostRootPattern {
	forms := []string{root}
	if slashed := strings.ReplaceAll(root, `\`, "/"); slashed != root {
		forms = append(forms, slashed)
	}

	seen := make(map[string]bool)
	var patterns []hostRootPattern
	add := func(text string, escaped bool) {
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		patterns = append(patterns, hostRootPattern{text: text, escaped: escaped})
	}
	for _, form := range forms {
		// 带分隔符的比裸根长，先试：根后面的那个分隔符就一并被吃掉。
		add(form+`\`, false)
		add(form+"/", false)
		// 转义写法：`C:\\Users\\x\\proj` 这种。
		if escaped := strings.ReplaceAll(form, `\`, `\\`); escaped != form {
			add(escaped+`\\`, true)
			add(escaped, true)
		}
		add(form, false)
	}
	sort.SliceStable(patterns, func(i, j int) bool {
		return len(patterns[i].text) > len(patterns[j].text)
	})
	return patterns
}

// matchHostRoot 在 text 的开头找最长的根写法（patterns 已按长度降序）。
func matchHostRoot(text string, patterns []hostRootPattern) (hostRootPattern, bool) {
	for _, pattern := range patterns {
		if hasFoldPrefix(text, pattern.text) {
			return pattern, true
		}
	}
	return hostRootPattern{}, false
}

// hasFoldPrefix 判断 text 是否以 prefix 开头，只对 ASCII 做大小写折叠。
//
// 不用 strings.EqualFold/ToLower：路径可能含非 ASCII 字符，ToLower 会改变
// 字节长度，下标就对不上原文了。ASCII 折叠已经覆盖盘符与常见目录名。
func hasFoldPrefix(text, prefix string) bool {
	if len(text) < len(prefix) {
		return false
	}
	for index := 0; index < len(prefix); index++ {
		if lowerASCII(text[index]) != lowerASCII(prefix[index]) {
			return false
		}
	}
	return true
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

// isHostPathByte 判断一个字节是不是路径正文（用于跟在世界根后面的那一段）。
func isHostPathByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	case c >= 0x80:
		// 非 ASCII 文件名的 UTF-8 字节：照算路径正文，但内容不改。
		return true
	}
	switch c {
	case '_', '-', '.', '/', '\\':
		return true
	}
	return false
}
