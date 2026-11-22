package auth

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const unlimitedBudget = -1

type Rights struct {
	read     []string
	write    []string
	exec     []string
	net      bool
	maxBytes int64
	maxAtoms int
}

type Options struct {
	Read     []string
	Write    []string
	Exec     []string
	Net      bool
	MaxBytes int64
	MaxAtoms int
}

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

func (r Rights) Within(parent Rights) error {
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

func checkBudgetWithin(label string, child, parent int64) error {
	switch {
	case parent == unlimitedBudget:
		return nil
	case child == unlimitedBudget:
		return fmt.Errorf("权限越界：子权限的%s为不设上限(-1)，父权限只有上限 %d", label, parent)
	case child > parent:
		return fmt.Errorf("权限越界：%s %d 超过父权限的 %d", label, child, parent)
	}
	return nil
}

func Attenuate(parent, child Rights) (Rights, error) {
	if err := child.Within(parent); err != nil {
		return Rights{}, err
	}
	return Rights{
		read:     cloneStrings(child.read),
		write:    cloneStrings(child.write),
		exec:     cloneStrings(child.exec),
		net:      child.net,
		maxBytes: child.maxBytes,
		maxAtoms: child.maxAtoms,
	}, nil
}

func (r Rights) MaxBytes() int64 { return r.maxBytes }

func (r Rights) MaxAtoms() int { return r.maxAtoms }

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

func (r Rights) equal(other Rights) bool {
	return r.net == other.net &&
		r.maxBytes == other.maxBytes &&
		r.maxAtoms == other.maxAtoms &&
		equalStrings(r.read, other.read) &&
		equalStrings(r.write, other.write) &&
		equalStrings(r.exec, other.exec)
}

func pathsWithin(child, parent []string, kind string) error {
	for _, pattern := range child {
		childSegments, ok := parsePattern(pattern)
		if !ok {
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
