// Package auth 是「可逆的 bash」运行时的权限格闸门：每条原子指令落地前都必须
// 先问一句「它在不在本 session 的权限内」。
//
// 权限形状是一条链：
//
//	用户 ⊇ session ⊇ 单条指令
//
// 这条链只能向下走。原因不是「调用方自觉」，而是 API 的形状：包内除了
// Attenuate 没有第二个能产出 Rights 的函数，而 Attenuate 唯一做的事就是先证明
// child ⊆ parent，不成立就报错。这是 capability 系统里的衰减（attenuation）：
// 权限是「持有即可用」的引用，派生只能减去权力；ACL 那种「查表看谁被允许」
// 的模型只要留下一个可写入口，任何调用方都能把自己加进表里。
//
// 零值 Rights 是「什么都没有」，所以每个 AllowsX 在零值时都拒绝。这一点必须
// 是结构性的：Go 允许用字面量绕开 Attenuate 直接构造 Rights，如果判定函数对
// 「没有配置」给出默认放行，那么越权只需要一次 &auth.Rights{} 字面量。宁可
// 让未配置的 session 寸步难行，也不能让默认值成为后门。
//
// 路径匹配是刻意保守的：本包只做词法判定，不解析符号链接、不碰磁盘、不做
// 大小写折叠，也不试图和操作系统的路径语义完全一致。凡是拿不准的输入（绝对
// 路径、任何一段是 . 或 ..、空段、反斜杠、卷标/冒号、控制字符）一律拒绝。
// 匹配宽一格，闸门就漏一格；匹配保守一格，最坏只是合法操作被叫停，调用方
// 可以请用户放宽权限，但不能替用户放宽。
package auth

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Rights 是一组权限。零值表示什么都没有。
type Rights struct {
	Read     []string // 允许读的路径模式
	Write    []string // 允许写的路径模式
	Exec     []string // 允许调用的外部程序名
	Net      bool     // 是否允许网络出口
	MaxBytes int64    // 这个 session 累计可写的字节数；0 表示不许写
	MaxAtoms int      // 累计可执行的原子数上限；0 表示不许执行
}

// Within 判断 r 是否被 parent 包含。不包含就返回一个说清差在哪的错误。
//
// 这里逐项比较，而不是把权限摊平成「路径集合的并集」再比大小：Read/Write
// 是两个独立的授权面，把一条写模式塞进读集合里不该被当成「已经覆盖」。
//
// 判定是保守的：只有能证明 child 的每个模式都被 parent 的某个模式覆盖时才
// 通过；证明不了就报错。宁可在派生时拒绝一个其实合法的子集，也不能放过一个
// 越界的子集——前者调用方可以重试，后者是不可逆的提权。
func (r Rights) Within(parent Rights) error {
	// 自反是格的基本要求。先做字面相等短路，A1 才能对任意字面量成立，哪怕
	// 那个字面量里的模式是畸形的（相等的两份权限当然互相包含）。
	if r.equal(parent) {
		return nil
	}
	if r.MaxBytes < 0 || r.MaxAtoms < 0 {
		return fmt.Errorf("权限不合法：预算不能为负数（MaxBytes=%d, MaxAtoms=%d）", r.MaxBytes, r.MaxAtoms)
	}
	if parent.MaxBytes < 0 || parent.MaxAtoms < 0 {
		return fmt.Errorf("父权限不合法：预算不能为负数（MaxBytes=%d, MaxAtoms=%d）", parent.MaxBytes, parent.MaxAtoms)
	}
	if err := pathsWithin(r.Read, parent.Read, "读"); err != nil {
		return err
	}
	if err := pathsWithin(r.Write, parent.Write, "写"); err != nil {
		return err
	}
	if err := execWithin(r.Exec, parent.Exec); err != nil {
		return err
	}
	if r.Net && !parent.Net {
		return fmt.Errorf("权限越界：网络出口不能从关闭变为开启")
	}
	if r.MaxBytes > parent.MaxBytes {
		return fmt.Errorf("权限越界：写预算 MaxBytes=%d 超过父权限的 %d", r.MaxBytes, parent.MaxBytes)
	}
	if r.MaxAtoms > parent.MaxAtoms {
		return fmt.Errorf("权限越界：原子数上限 MaxAtoms=%d 超过父权限的 %d", r.MaxAtoms, parent.MaxAtoms)
	}
	return nil
}

// Attenuate 派生一个新权限集：child 必须在 parent 之内，否则报错。
// 这是**唯一**能构造出非零 Rights 的方式。
//
// 它不合并、不取并集、不接受任何「再给一点」的请求，也不存在一个「把 parent
// 和 child 合在一起」的便利函数——那种函数一旦存在，session 就能靠它给自己
// 加权限。失败时返回零值权限，绝不回退成 parent：调用方拿到零值时什么都做
// 不了，比拿到一个「差不多」的宽权限安全。
func Attenuate(parent, child Rights) (Rights, error) {
	if err := child.Within(parent); err != nil {
		return Rights{}, err
	}
	// 复制切片，避免派生结果和参数共享底层数组：调用方之后 append 自己的
	// 模式时，不应该悄悄改到另一个 session 已经判定过的权限。
	return Rights{
		Read:     cloneStrings(child.Read),
		Write:    cloneStrings(child.Write),
		Exec:     cloneStrings(child.Exec),
		Net:      child.Net,
		MaxBytes: child.MaxBytes,
		MaxAtoms: child.MaxAtoms,
	}, nil
}

// AllowsRead 是单条读指令的判定。零权限、非法路径、不匹配模式都拒绝。
func (r Rights) AllowsRead(path string) error {
	if len(r.Read) == 0 {
		return fmt.Errorf("拒绝读取 %q：本 session 没有任何读权限", path)
	}
	segments, err := parsePath(path)
	if err != nil {
		return fmt.Errorf("拒绝读取 %q：%v", path, err)
	}
	for _, pattern := range r.Read {
		patternSegments, ok := parsePattern(pattern)
		if !ok {
			continue
		}
		if matchesPattern(segments, patternSegments) {
			return nil
		}
	}
	return fmt.Errorf("拒绝读取 %q：不匹配本 session 的读模式 %s", path, formatList(r.Read))
}

// AllowsWrite 是单条写指令的判定。
//
// MaxBytes 参与判定而不是只做记账：字段语义是「0 表示不许写」。如果这里只
// 看路径、把预算留给执行层，那么 Write: ["**"], MaxBytes: 0 的权限集照样能
// 写出任意字节，闸门等于没关。执行层仍需按实际字节扣减，否则同一份权限可以
// 反复使用；但那是在这里已经放行之后的第二道约束，不能替代这里。
func (r Rights) AllowsWrite(path string) error {
	if len(r.Write) == 0 {
		return fmt.Errorf("拒绝写入 %q：本 session 没有任何写权限", path)
	}
	if r.MaxBytes <= 0 {
		return fmt.Errorf("拒绝写入 %q：本 session 的写预算为 0（0 表示不许写）", path)
	}
	segments, err := parsePath(path)
	if err != nil {
		return fmt.Errorf("拒绝写入 %q：%v", path, err)
	}
	for _, pattern := range r.Write {
		patternSegments, ok := parsePattern(pattern)
		if !ok {
			continue
		}
		if matchesPattern(segments, patternSegments) {
			return nil
		}
	}
	return fmt.Errorf("拒绝写入 %q：不匹配本 session 的写模式 %s", path, formatList(r.Write))
}

// AllowsExec 是单条外部程序调用的判定。
//
// 程序名按逐字节完全相等比较，不做通配也不做大小写折叠：`git*` 这样的授权
// 等于把前缀相同的任意程序（包括攻击者放进 PATH 的同名文件）都放进来。授权
// 表里写的是什么，就只能启动什么。带路径分隔符的写法一律拒绝——那会把「允许
// 哪个程序」偷换成「允许哪个路径」，绕过 Exec 白名单。
func (r Rights) AllowsExec(program string) error {
	if len(r.Exec) == 0 {
		return fmt.Errorf("拒绝执行 %q：本 session 没有任何执行权限", program)
	}
	if r.MaxAtoms <= 0 {
		return fmt.Errorf("拒绝执行 %q：本 session 的原子预算为 0（0 表示不许执行）", program)
	}
	if !validExecName(program) {
		return fmt.Errorf("拒绝执行 %q：程序名必须是纯名字，不能含路径分隔符", program)
	}
	if !containsString(r.Exec, program) {
		return fmt.Errorf("拒绝执行 %q：不在本 session 的可执行列表 %s 里", program, formatList(r.Exec))
	}
	return nil
}

// equal 是整个 Rights 的字面相等（切片按顺序逐项比较）。它只用来给自反性
// 开一条恒成立的短路，不参与任何「放宽」判断。
func (r Rights) equal(other Rights) bool {
	return r.Net == other.Net &&
		r.MaxBytes == other.MaxBytes &&
		r.MaxAtoms == other.MaxAtoms &&
		equalStrings(r.Read, other.Read) &&
		equalStrings(r.Write, other.Write) &&
		equalStrings(r.Exec, other.Exec)
}

// pathsWithin 要求 child 的每一条路径模式都被 parent 的某一条模式覆盖。
// 空 child 是空集，对任何 parent 都成立（A3）；非空 child 对空 parent 必失败。
func pathsWithin(child, parent []string, kind string) error {
	for _, pattern := range child {
		childSegments, ok := parsePattern(pattern)
		if !ok {
			// 畸形模式不当作「空集」静默跳过：那会让配置错误看起来像一次成功
			// 的衰减。拒绝，让人看见。
			return fmt.Errorf("权限不合法：%s路径模式 %q 不是合法的世界根相对模式", kind, pattern)
		}
		covered := false
		for _, candidate := range parent {
			parentSegments, ok := parsePattern(candidate)
			if !ok {
				continue
			}
			if patternCovers(parentSegments, childSegments) {
				covered = true
				break
			}
		}
		if !covered {
			return fmt.Errorf("权限越界：%s路径模式 %q 不被父权限 %s 覆盖", kind, pattern, formatList(parent))
		}
	}
	return nil
}

// execWithin 要求 child 的每个程序名都逐字节出现在 parent 列表里。
func execWithin(child, parent []string) error {
	for _, program := range child {
		if !validExecName(program) {
			return fmt.Errorf("权限不合法：执行权限里的程序名 %q 必须是纯名字，不能含路径分隔符", program)
		}
		if !containsString(parent, program) {
			return fmt.Errorf("权限越界：程序 %q 不在父权限的可执行列表 %s 里", program, formatList(parent))
		}
	}
	return nil
}

// validExecName 判断一个程序名是不是「纯名字」：不含 /、\、:，不含控制字符。
// 这三个字符分别代表路径分隔、Windows 路径分隔、卷标/备用数据流；允许它们
// 就等于让 Exec 白名单退化成路径白名单。
func validExecName(name string) bool {
	if name == "" || name == "." || name == ".." || !utf8.ValidString(name) {
		return false
	}
	if strings.ContainsAny(name, `/\:`) {
		return false
	}
	return strings.IndexFunc(name, unicode.IsControl) < 0
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func formatList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = fmt.Sprintf("%q", value)
	}
	return "[" + strings.Join(quoted, " ") + "]"
}
