// Package auth 是「可逆的 bash」运行时的权限格闸门：每条原子指令落地前都必须
// 先问一句「它在不在本 session 的权限内」。
//
// 权限形状是一条链：
//
//	用户 ⊇ session ⊇ 单条指令
//
// 这条链只能向下走，而且是结构性的：Rights 的字段全部不导出，包外不能用字面量
// 拼出一个权限集；能产出 Rights 的入口只有两个——
//
//   - Grant：用户层把自己的授权写下来（唯一不检查 parent 的入口，只能由受信任
//     的用户策略代码调用）；
//   - Attenuate：从已有权限派生，先证明 child ⊆ parent，不成立就报错。
//
// 因此包外想「给自己加一点」时，连表达这个意图的类型都没有；这比 ACL 那种
// 「查表看谁被允许」的模型更硬：ACL 只要留下一个可写入口，调用方就能把自己
// 加进表里。Attenuate 是 capability 系统里的衰减（attenuation），派生只能减去
// 权力。
//
// 零值 Rights 是「什么都没有」，所以每个 AllowsX 在零值时都拒绝。预算的语义
// 也是 fail-closed：0 表示不许写/不许执行，-1 才是「显式的不设上限」；忘记设
// 预算的结果是拒绝，而不是默默放大。想放宽必须写下 -1，这是一个需要人来做出的
// 决定。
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

// unlimitedBudget 是「不设上限」的显式写法。只认 -1，是为了让 0 保持「不许」
// 的零值语义：如果 0 或任意负数都被解释成无限，那么忘记设置预算就会变成最大
// 授权。
const unlimitedBudget = -1

// Rights 是一组权限。零值表示什么都没有。
//
// 字段刻意不导出：包外用字面量构造不出任何非零权限，也就构造不出超集。读取
// 能力只通过 MaxBytes/MaxAtoms 两个 getter 暴露；路径规则本身不对外暴露，
// 调用方只能问「这条路径行不行」，拿不到模式去自行解释。
type Rights struct {
	read     []string // 允许读的路径模式
	write    []string // 允许写的路径模式
	exec     []string // 允许调用的外部程序名
	net      bool     // 是否允许网络出口
	maxBytes int64    // 累计可写字节数：0 不许写，-1 不设上限
	maxAtoms int      // 累计原子数上限：0 不许执行，-1 不设上限
}

// Options 是用户层授权（Grant）的输入。
//
// 这里允许宽：它表达的是「用户此刻愿意给什么」，所以字段可以导出；但它不是
// Rights 本身，不能拿来冒充一个已衰减的权限集。Grant 会校验每个模式/程序名
// 的写法，并落实 -1/0/正数的预算语义。
type Options struct {
	Read     []string // 允许读的路径模式
	Write    []string // 允许写的路径模式
	Exec     []string // 允许调用的外部程序名
	Net      bool     // 是否允许网络出口
	MaxBytes int64    // 0 不许写，-1 不设上限，其余负数非法
	MaxAtoms int      // 0 不许执行，-1 不设上限，其余负数非法
}

// Grant 是用户权限的入口：把用户当前愿意授予的全部权力写成一个 Rights。
//
// 它是唯一不检查 parent 的构造函数，因此只能由受信任的「询问用户/读取用户
// 配置」那一层调用。本包无法在同一个进程里区分用户确认层和 session 代码——
// 这是 Go 的边界，也是本包剩下的主要风险：拿到 Grant 调用权的代码可以给
// 自己发任意权限。调用点必须放在策略层，而不是让模型/指令直接触达。
func Grant(opts Options) (Rights, error) {
	if opts.MaxBytes < unlimitedBudget {
		return Rights{}, fmt.Errorf("授权不合法：MaxBytes=%d 只能是 -1（不设上限）、0（不许写）或正数", opts.MaxBytes)
	}
	if opts.MaxAtoms < unlimitedBudget {
		return Rights{}, fmt.Errorf("授权不合法：MaxAtoms=%d 只能是 -1（不设上限）、0（不许执行）或正数", opts.MaxAtoms)
	}
	for _, pattern := range opts.Read {
		if _, ok := parsePattern(pattern); !ok {
			return Rights{}, fmt.Errorf("授权不合法：读路径模式 %q 不是合法的世界根相对模式", pattern)
		}
	}
	for _, pattern := range opts.Write {
		if _, ok := parsePattern(pattern); !ok {
			return Rights{}, fmt.Errorf("授权不合法：写路径模式 %q 不是合法的世界根相对模式", pattern)
		}
	}
	for _, program := range opts.Exec {
		if !validExecName(program) {
			return Rights{}, fmt.Errorf("授权不合法：程序名 %q 必须是纯名字，不能含路径分隔符", program)
		}
	}
	return Rights{
		read:     cloneStrings(opts.Read),
		write:    cloneStrings(opts.Write),
		exec:     cloneStrings(opts.Exec),
		net:      opts.Net,
		maxBytes: opts.MaxBytes,
		maxAtoms: opts.MaxAtoms,
	}, nil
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
	// 那个字面量是包内测试拼出来的畸形值（相等的两份权限当然互相包含）。
	if r.equal(parent) {
		return nil
	}
	if r.maxBytes < unlimitedBudget || r.maxAtoms < unlimitedBudget {
		return fmt.Errorf("权限不合法：预算只能是 -1（不设上限）、0 或正数（MaxBytes=%d, MaxAtoms=%d）", r.maxBytes, r.maxAtoms)
	}
	if parent.maxBytes < unlimitedBudget || parent.maxAtoms < unlimitedBudget {
		return fmt.Errorf("父权限不合法：预算只能是 -1（不设上限）、0 或正数（MaxBytes=%d, MaxAtoms=%d）", parent.maxBytes, parent.maxAtoms)
	}
	if err := pathsWithin(r.read, parent.read, "读"); err != nil {
		return err
	}
	if err := pathsWithin(r.write, parent.write, "写"); err != nil {
		return err
	}
	if err := execWithin(r.exec, parent.exec); err != nil {
		return err
	}
	if r.net && !parent.net {
		return fmt.Errorf("权限越界：网络出口不能从关闭变为开启")
	}
	if err := checkBudgetWithin("写预算", r.maxBytes, parent.maxBytes); err != nil {
		return err
	}
	if err := checkBudgetWithin("原子数上限", int64(r.maxAtoms), int64(parent.maxAtoms)); err != nil {
		return err
	}
	return nil
}

// checkBudgetWithin 判断子预算是否被父预算覆盖。
//
// 这里必须写成显式的三分支，不能用 child <= parent 的数值比较：-1 表示「不设
// 上限」，数值上 -1 <= 100 成立，但「无上限」绝不能被有限父权限包含。同理
// parent == -1 时，任何合法的 child（含另一个 -1）都在内。
func checkBudgetWithin(label string, child, parent int64) error {
	switch {
	case parent == unlimitedBudget:
		// 父权限不设上限：子权限写什么（-1、0 或正数）都不会更宽。
		return nil
	case child == unlimitedBudget:
		// 子权限想无上限，但父权限有具体上限：这是提权，必须拒绝。
		return fmt.Errorf("权限越界：子权限的%s为不设上限(-1)，父权限只有上限 %d", label, parent)
	case child > parent:
		return fmt.Errorf("权限越界：%s %d 超过父权限的 %d", label, child, parent)
	}
	return nil
}

// Attenuate 派生一个新权限集：child 必须在 parent 之内，否则报错。
// 这是唯一能派生 Rights 的方式。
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
		read:     cloneStrings(child.read),
		write:    cloneStrings(child.write),
		exec:     cloneStrings(child.exec),
		net:      child.net,
		maxBytes: child.maxBytes,
		maxAtoms: child.maxAtoms,
	}, nil
}

// MaxBytes 返回写预算：-1 表示不设上限，0 表示不许写，正数表示累计字节数。
func (r Rights) MaxBytes() int64 { return r.maxBytes }

// MaxAtoms 返回原子预算：-1 表示不设上限，0 表示不许执行，正数表示累计原子数。
func (r Rights) MaxAtoms() int { return r.maxAtoms }

// AllowsRead 是单条读指令的判定。零权限、非法路径、不匹配模式都拒绝。
func (r Rights) AllowsRead(path string) error {
	if len(r.read) == 0 {
		return fmt.Errorf("拒绝读取 %q：本 session 没有任何读权限", path)
	}
	segments, err := parsePath(path)
	if err != nil {
		return fmt.Errorf("拒绝读取 %q：%v", path, err)
	}
	for _, pattern := range r.read {
		patternSegments, ok := parsePattern(pattern)
		if !ok {
			continue
		}
		if matchesPattern(segments, patternSegments) {
			return nil
		}
	}
	return fmt.Errorf("拒绝读取 %q：不匹配本 session 的读模式 %s", path, formatList(r.read))
}

// AllowsWrite 是单条写指令的判定。
//
// 预算是写权限的一部分而不是统计信息：0 表示不许写，-1 才是无上限。如果这里
// 只看路径、把预算留给执行层，那么 Write: ["**"], MaxBytes: 0 的权限集照样能
// 写出任意字节，闸门等于没关。执行层仍需按实际字节扣减，否则同一份权限可以
// 反复使用；但那是在这里已经放行之后的第二道约束，不能替代这里。
func (r Rights) AllowsWrite(path string) error {
	if len(r.write) == 0 {
		return fmt.Errorf("拒绝写入 %q：本 session 没有任何写权限", path)
	}
	if r.maxBytes == 0 {
		return fmt.Errorf("拒绝写入 %q：本 session 的写预算为 0（0 表示不许写）", path)
	}
	if r.maxBytes < unlimitedBudget {
		return fmt.Errorf("拒绝写入 %q：本 session 的写预算 %d 非法", path, r.maxBytes)
	}
	segments, err := parsePath(path)
	if err != nil {
		return fmt.Errorf("拒绝写入 %q：%v", path, err)
	}
	for _, pattern := range r.write {
		patternSegments, ok := parsePattern(pattern)
		if !ok {
			continue
		}
		if matchesPattern(segments, patternSegments) {
			return nil
		}
	}
	return fmt.Errorf("拒绝写入 %q：不匹配本 session 的写模式 %s", path, formatList(r.write))
}

// AllowsExec 是单条外部程序调用的判定。
//
// 程序名按逐字节完全相等比较，不做通配也不做大小写折叠：`git*` 这样的授权
// 等于把前缀相同的任意程序（包括攻击者放进 PATH 的同名文件）都放进来。授权
// 表里写的是什么，就只能启动什么。带路径分隔符的写法一律拒绝——那会把「允许
// 哪个程序」偷换成「允许哪个路径」，绕过 Exec 白名单。
func (r Rights) AllowsExec(program string) error {
	if len(r.exec) == 0 {
		return fmt.Errorf("拒绝执行 %q：本 session 没有任何执行权限", program)
	}
	if r.maxAtoms == 0 {
		return fmt.Errorf("拒绝执行 %q：本 session 的原子预算为 0（0 表示不许执行）", program)
	}
	if r.maxAtoms < unlimitedBudget {
		return fmt.Errorf("拒绝执行 %q：本 session 的原子预算 %d 非法", program, r.maxAtoms)
	}
	if !validExecName(program) {
		return fmt.Errorf("拒绝执行 %q：程序名必须是纯名字，不能含路径分隔符", program)
	}
	if !containsString(r.exec, program) {
		return fmt.Errorf("拒绝执行 %q：不在本 session 的可执行列表 %s 里", program, formatList(r.exec))
	}
	return nil
}

// equal 是整个 Rights 的字面相等（切片按顺序逐项比较）。它只用来给自反性
// 开一条恒成立的短路，不参与任何「放宽」判断。
func (r Rights) equal(other Rights) bool {
	return r.net == other.net &&
		r.maxBytes == other.maxBytes &&
		r.maxAtoms == other.maxAtoms &&
		equalStrings(r.read, other.read) &&
		equalStrings(r.write, other.write) &&
		equalStrings(r.exec, other.exec)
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
