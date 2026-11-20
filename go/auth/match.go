package auth

// 路径模式匹配与包含判定。
//
// 语义只有两类通配符：
//   - `*`  匹配一个路径段内的任意字符（不含 `/`）；
//   - `**` 作为**整个段**出现时，匹配一段或多段（至少一段）。
//
// `**` 要求至少一段，是为了让 `src/**` 不覆盖 `src` 本身：目录名不是它下面
// 的内容。`*` 在段内连续出现（包括 `a**b`）等价于一个 `*`，因为「任意字符」
// 和「任意字符再任意字符」是同一个语言；这种写法照常匹配，不另做展开。
//
// 匹配全程是词法的，并且故意保守：
//   - 不做路径清洗。出现 `/../`、`/./`、`//`、尾随 `/`、反斜杠、冒号、控制
//     字符、非法 UTF-8 的输入直接判为非法，绝不「先规范化再匹配」——清洗器
//     和真实文件系统对同一串字节的理解一旦有分歧，`a/../b` 就会在清洗后变成
//     一个权限内路径，而在系统调用里仍是另一个。
//   - 不解析符号链接、不碰磁盘、不做大小写折叠。这些属于 world 层的职责；
//     本层只回答「这串字节在不在模式的语言里」。
//   - 只有能证明包含时才返回真。证明不了就返回假，让调用方被拒绝。

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// parsePattern 把模式切成段。非法模式返回 ok=false。
//
// 模式必须是世界根相对的：不能以 `/` 开头，不能有空的段，不能有 `.`/`..`
// 段，不能有反斜杠和冒号（Windows 的路径分隔、卷标、备用数据流），不能有
// 控制字符。模式里允许 `*` 和整段的 `**`。
func parsePattern(pattern string) ([]string, bool) {
	if pattern == "" || !utf8.ValidString(pattern) {
		return nil, false
	}
	if strings.HasPrefix(pattern, "/") || strings.HasSuffix(pattern, "/") {
		return nil, false
	}
	if strings.ContainsAny(pattern, `\:`) {
		return nil, false
	}
	if strings.IndexFunc(pattern, unicode.IsControl) >= 0 {
		return nil, false
	}
	segments := strings.Split(pattern, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return nil, false
		}
	}
	return segments, true
}

// parsePath 把待判定的路径切成段。任何不确定的写法都返回错误，而不是尝试
// 修正。错误文本只说原因，方便调用方定位。
func parsePath(path string) ([]string, error) {
	if path == "" {
		return nil, fmt.Errorf("路径为空")
	}
	if !utf8.ValidString(path) {
		return nil, fmt.Errorf("不是合法的 UTF-8")
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) {
		return nil, fmt.Errorf("不是世界根相对路径")
	}
	if strings.HasSuffix(path, "/") {
		return nil, fmt.Errorf("带尾随斜杠，路径含义不确定")
	}
	if strings.ContainsAny(path, `\:`) {
		return nil, fmt.Errorf("含反斜杠或冒号（路径分隔/卷标/备用数据流），拒绝猜测")
	}
	if strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("含控制字符")
	}
	segments := strings.Split(path, "/")
	for _, segment := range segments {
		switch segment {
		case "":
			return nil, fmt.Errorf("含空路径段")
		case ".":
			return nil, fmt.Errorf("含 . 路径段")
		case "..":
			return nil, fmt.Errorf("含 .. 路径段")
		}
	}
	return segments, nil
}

// matchSegment 判断一个段模式是否匹配一个路径段。段内只有 `*` 有特殊含义；
// 经典的回溯 greedy 算法，`*` 吃掉得越少越先试，复杂度线性。
func matchSegment(pattern, segment string) bool {
	pat := []rune(pattern)
	seg := []rune(segment)

	patternIndex, segmentIndex := 0, 0
	star := -1
	starMatch := 0
	for segmentIndex < len(seg) {
		if patternIndex < len(pat) && pat[patternIndex] == '*' {
			// 先让这个 `*` 一个字符都不吃，记下回退点。
			star = patternIndex
			starMatch = segmentIndex
			patternIndex++
			continue
		}
		if patternIndex < len(pat) && pat[patternIndex] == seg[segmentIndex] {
			patternIndex++
			segmentIndex++
			continue
		}
		if star >= 0 {
			// 回退：让最近的 `*` 多吃一个字符。
			starMatch++
			segmentIndex = starMatch
			patternIndex = star + 1
			continue
		}
		return false
	}
	for patternIndex < len(pat) && pat[patternIndex] == '*' {
		patternIndex++
	}
	return patternIndex == len(pat)
}

// matchesPattern 判断一条路径是否整体匹配一个模式。`**` 至少要吃掉一段，
// 所以它不能匹配「零段」——`src/**` 不覆盖 `src`。
func matchesPattern(segments, pattern []string) bool {
	type state struct{ patternIndex, segmentIndex int }
	memo := make(map[state]bool)

	var match func(patternIndex, segmentIndex int) bool
	match = func(patternIndex, segmentIndex int) bool {
		key := state{patternIndex, segmentIndex}
		if cached, ok := memo[key]; ok {
			return cached
		}
		var result bool
		switch {
		case patternIndex == len(pattern):
			result = segmentIndex == len(segments)
		case pattern[patternIndex] == "**":
			// `**` 吃掉一段到剩下的全部；下界是 +1，保证至少一段。
			for next := segmentIndex + 1; next <= len(segments); next++ {
				if match(patternIndex+1, next) {
					result = true
					break
				}
			}
		case segmentIndex < len(segments):
			result = matchSegment(pattern[patternIndex], segments[segmentIndex]) &&
				match(patternIndex+1, segmentIndex+1)
		}
		memo[key] = result
		return result
	}
	return match(0, 0)
}

// patternCovers 判断 parent 模式的语言是否包含 child 模式的语言。
//
// 这是 Within 的核心，必须是**前序**（自反且传递），否则 A1/A2 不成立。规则：
//
//   - parent 的 `**` 可以覆盖 child 的一整段连续 token（至少一个），
//     因为 `**` 接受任意多段；
//   - parent 的段模式只能覆盖 child 的一个段模式，并且要求在「把 child 段里
//     的 `*` 当作普通字符」之后 parent 能匹配它。
//
// 第二条为什么是保守且可靠的：child 的 `*` 可以展开成任意字符串，但 parent
// 的 `*` 同样可以吸收任意字符串；child 的字面字符必须按原顺序出现在 parent
// 的字面约束里。把 child 的 `*` 当普通字符去匹配 parent，等价于检查「parent
// 的每个字面片段都能在 child 的固定字面里按序找到」，因此 child 展开出的任何
// 字符串仍然落在 parent 里。它不完整（例如 `*a*b` 不认 `*ab` 是子集），但只
// 会多拒绝，不会多放行。
//
// 单段的这条关系本身也传递：若 q 匹配 p 的原始串、p 匹配 c 的原始串，则 q
// 匹配 c 的原始串（q 的字面字符只能落在 p 的字面字符上，p 的字面字符又只能
// 落在 c 的字面字符上，q 的 `*` 吸收中间的 `*` 和任意展开）。因此整体判定
// 也是传递的。
func patternCovers(parent, child []string) bool {
	type state struct{ parentIndex, childIndex int }
	memo := make(map[state]bool)

	var covers func(parentIndex, childIndex int) bool
	covers = func(parentIndex, childIndex int) bool {
		key := state{parentIndex, childIndex}
		if cached, ok := memo[key]; ok {
			return cached
		}
		var result bool
		switch {
		case parentIndex == len(parent):
			result = childIndex == len(child)
		case parent[parentIndex] == "**":
			for next := childIndex + 1; next <= len(child); next++ {
				if covers(parentIndex+1, next) {
					result = true
					break
				}
			}
		case childIndex < len(child) && child[childIndex] != "**":
			// 注意第二个参数是 child 的段模式原文：里面的 `*` 是普通字符。
			if matchSegment(parent[parentIndex], child[childIndex]) {
				result = covers(parentIndex+1, childIndex+1)
			}
		}
		memo[key] = result
		return result
	}
	return covers(0, 0)
}
