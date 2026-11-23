package perm

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"reassay/auth"
)

type Kind string

const (
	KindRead      Kind = "read"
	KindWrite     Kind = "write"
	KindExecute   Kind = "execute"
	KindConfigure Kind = "configure"
	KindDelegate  Kind = "delegate"
)

func (k Kind) String() string { return string(k) }

type Scope struct {
	WorkspaceID     string
	PathPrefix      string
	SessionID       string
	ConfigurationID string
}

type Options struct {
	auth.Options
	Scope    Scope
	Kinds    []Kind
	Delegate bool
}

type Capability struct {
	scope    Scope
	kinds    []Kind
	delegate bool
	rights   auth.Rights
	opts     auth.Options
}

func Grant(opts Options) (Capability, error) {
	scope, err := normalizeScope(opts.Scope)
	if err != nil {
		return Capability{}, err
	}
	kinds, delegate, err := normalizeKinds(opts.Kinds, opts.Delegate)
	if err != nil {
		return Capability{}, err
	}
	rights, err := auth.Grant(opts.Options)
	if err != nil {
		return Capability{}, err
	}
	return Capability{
		scope:    scope,
		kinds:    kinds,
		delegate: delegate,
		rights:   rights,
		opts:     cloneAuthOptions(opts.Options),
	}, nil
}

func Attenuate(parent, child Capability) (Capability, error) {
	for _, kind := range child.kinds {
		if !knownKind(kind) {
			return Capability{}, fmt.Errorf("权限不合法：未知权限种类 %q", kind)
		}
		if !parent.hasKind(kind) {
			return Capability{}, fmt.Errorf("权限越界：子权限新增了父权限没有的种类 %q", kind)
		}
	}
	if child.delegate && !parent.delegate {
		return Capability{}, fmt.Errorf("权限越界：子权限不能新增 delegate 能力")
	}
	if child.hasKind(KindDelegate) && !child.delegate {
		return Capability{}, fmt.Errorf("权限不合法：delegate 种类必须与 Delegate 能力一致")
	}
	if err := scopeWithin(parent.scope, child.scope); err != nil {
		return Capability{}, err
	}
	if err := child.rights.Within(parent.rights); err != nil {
		return Capability{}, err
	}
	return cloneCapability(child), nil
}

func (c Capability) Scope() Scope { return c.scope }

func (c Capability) Kinds() []Kind { return cloneKinds(c.kinds) }

func (c Capability) Delegate() bool { return c.delegate }

func (c Capability) Narrow(childSession string, delegate bool) (Capability, error) {
	target, err := normalizeID("session", childSession)
	if err != nil {
		return Capability{}, err
	}
	if target == "" {
		return Capability{}, fmt.Errorf("权限越界：子会话必须给出会话标识，父会话范围是 %q", c.scope.SessionID)
	}
	if delegate && !c.delegate {
		return Capability{}, fmt.Errorf("权限越界：父能力不可委派，子能力不能新增 delegate")
	}
	narrowed := cloneCapability(c)
	narrowed.scope.SessionID = target
	if !delegate {
		narrowed.delegate = false
		narrowed.kinds = removeKind(narrowed.kinds, KindDelegate)
	}
	return narrowed, nil
}

func (c Capability) Rights() auth.Rights { return c.rights }

func (c Capability) Allows(kind Kind, scope Scope) error {
	if !knownKind(kind) {
		return fmt.Errorf("拒绝：未知权限种类 %q", kind)
	}
	requested, err := normalizeScope(scope)
	if err != nil {
		return err
	}
	if !c.hasKind(kind) {
		return fmt.Errorf("拒绝 %s：该能力没有这种权限", kind)
	}
	if kind == KindDelegate && !c.delegate {
		return fmt.Errorf("拒绝 delegate：该能力不可委派")
	}
	return scopeWithin(c.scope, requested)
}

func (c Capability) AllowsRead(path string) error {
	if !c.hasKind(KindRead) {
		return fmt.Errorf("拒绝读取 %q：该能力没有读权限", path)
	}
	if err := c.withinPathScope(path); err != nil {
		return err
	}
	return c.rights.AllowsRead(path)
}

func (c Capability) AllowsWrite(path string) error {
	if !c.hasKind(KindWrite) {
		return fmt.Errorf("拒绝写入 %q：该能力没有写权限", path)
	}
	if err := c.withinPathScope(path); err != nil {
		return err
	}
	return c.rights.AllowsWrite(path)
}

func (c Capability) AllowsExec(program string) error {
	if !c.hasKind(KindExecute) {
		return fmt.Errorf("拒绝执行 %q：该能力没有执行权限", program)
	}
	return c.rights.AllowsExec(program)
}

func (c Capability) Digest() string {
	w := sha256.New()
	writeDigestString(w, "reassay/perm/capability/v1")
	writeDigestString(w, "scope.workspace")
	writeDigestString(w, c.scope.WorkspaceID)
	writeDigestString(w, "scope.path")
	writeDigestString(w, c.scope.PathPrefix)
	writeDigestString(w, "scope.session")
	writeDigestString(w, c.scope.SessionID)
	writeDigestString(w, "scope.configuration")
	writeDigestString(w, c.scope.ConfigurationID)
	kinds := cloneKinds(c.kinds)
	sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
	writeDigestString(w, "kinds")
	writeDigestInt(w, int64(len(kinds)))
	for _, kind := range kinds {
		writeDigestString(w, string(kind))
	}
	writeDigestString(w, "delegate")
	if c.delegate {
		writeDigestInt(w, 1)
	} else {
		writeDigestInt(w, 0)
	}
	writeDigestString(w, "auth.net")
	if c.opts.Net {
		writeDigestInt(w, 1)
	} else {
		writeDigestInt(w, 0)
	}
	writeDigestString(w, "auth.max_bytes")
	writeDigestInt(w, c.opts.MaxBytes)
	writeDigestString(w, "auth.max_atoms")
	writeDigestInt(w, int64(c.opts.MaxAtoms))
	for _, group := range []struct {
		label  string
		values []string
	}{
		{"auth.read", c.opts.Read},
		{"auth.write", c.opts.Write},
		{"auth.exec", c.opts.Exec},
	} {
		values := append([]string(nil), group.values...)
		sort.Strings(values)
		writeDigestString(w, group.label)
		writeDigestInt(w, int64(len(values)))
		for _, value := range values {
			writeDigestString(w, value)
		}
	}
	return hex.EncodeToString(w.Sum(nil))
}

func (c Capability) hasKind(kind Kind) bool {
	for _, existing := range c.kinds {
		if existing == kind {
			return true
		}
	}
	return false
}

func (c Capability) withinPathScope(path string) error {
	if c.scope.PathPrefix == "" {
		return nil
	}
	normalized, err := normalizePrefix(path)
	if err != nil {
		return err
	}
	if err := prefixWithin(c.scope.PathPrefix, normalized); err != nil {
		return fmt.Errorf("拒绝路径 %q：%v", path, err)
	}
	return nil
}

func knownKind(kind Kind) bool {
	switch kind {
	case KindRead, KindWrite, KindExecute, KindConfigure, KindDelegate:
		return true
	default:
		return false
	}
}

func normalizeKinds(kinds []Kind, delegate bool) ([]Kind, bool, error) {
	seen := make(map[Kind]bool, len(kinds)+1)
	normalized := make([]Kind, 0, len(kinds)+1)
	for _, kind := range kinds {
		if !knownKind(kind) {
			return nil, false, fmt.Errorf("授权不合法：未知权限种类 %q", kind)
		}
		if kind == KindDelegate && !delegate {
			return nil, false, fmt.Errorf("授权不合法：请求 delegate 种类时必须同时设置 Delegate")
		}
		if !seen[kind] {
			seen[kind] = true
			normalized = append(normalized, kind)
		}
	}
	if delegate && !seen[KindDelegate] {
		seen[KindDelegate] = true
		normalized = append(normalized, KindDelegate)
	}
	sort.Slice(normalized, func(i, j int) bool { return normalized[i] < normalized[j] })
	return normalized, delegate, nil
}

func normalizeScope(scope Scope) (Scope, error) {
	workspace, err := normalizeID("workspace", scope.WorkspaceID)
	if err != nil {
		return Scope{}, err
	}
	session, err := normalizeID("session", scope.SessionID)
	if err != nil {
		return Scope{}, err
	}
	configuration, err := normalizeID("configuration", scope.ConfigurationID)
	if err != nil {
		return Scope{}, err
	}
	path, err := normalizePrefix(scope.PathPrefix)
	if err != nil {
		return Scope{}, err
	}
	return Scope{
		WorkspaceID:     workspace,
		PathPrefix:      path,
		SessionID:       session,
		ConfigurationID: configuration,
	}, nil
}

func normalizeID(label, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("范围不合法：%s 不是合法的 UTF-8", label)
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("范围不合法：%s 含控制字符", label)
	}
	return value, nil
}

func normalizePrefix(prefix string) (string, error) {
	if prefix == "" {
		return "", nil
	}
	if !utf8.ValidString(prefix) {
		return "", fmt.Errorf("范围不合法：路径前缀不是合法的 UTF-8")
	}
	if strings.HasPrefix(prefix, "/") {
		return "", fmt.Errorf("范围不合法：路径前缀 %q 必须是世界根相对路径", prefix)
	}
	if strings.ContainsAny(prefix, `\:`) {
		return "", fmt.Errorf("范围不合法：路径前缀 %q 不能含反斜杠或冒号", prefix)
	}
	if strings.IndexFunc(prefix, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("范围不合法：路径前缀 %q 含控制字符", prefix)
	}
	trimmed := strings.TrimRight(prefix, "/")
	if trimmed == "" {
		return "", fmt.Errorf("范围不合法：路径前缀 %q 为空", prefix)
	}
	segments := strings.Split(trimmed, "/")
	for _, segment := range segments {
		switch segment {
		case "", ".", "..":
			return "", fmt.Errorf("范围不合法：路径前缀 %q 含空、. 或 .. 路径段", prefix)
		}
	}
	return strings.Join(segments, "/"), nil
}

func scopeWithin(parent, child Scope) error {
	parent, err := normalizeScope(parent)
	if err != nil {
		return err
	}
	child, err = normalizeScope(child)
	if err != nil {
		return err
	}
	if err := idWithin("workspace", parent.WorkspaceID, child.WorkspaceID); err != nil {
		return err
	}
	if err := idWithin("session", parent.SessionID, child.SessionID); err != nil {
		return err
	}
	if err := idWithin("configuration", parent.ConfigurationID, child.ConfigurationID); err != nil {
		return err
	}
	return prefixWithin(parent.PathPrefix, child.PathPrefix)
}

func idWithin(label, parent, child string) error {
	if parent == "" {
		return nil
	}
	if child == "" {
		return fmt.Errorf("权限越界：%s 范围为空，父范围是 %q", label, parent)
	}
	if child != parent {
		return fmt.Errorf("权限越界：%s 范围 %q 不在父范围 %q 内", label, child, parent)
	}
	return nil
}

func prefixWithin(parent, child string) error {
	if parent == "" {
		return nil
	}
	if child == parent {
		return nil
	}
	parentSegments := strings.Split(parent, "/")
	childSegments := strings.Split(child, "/")
	if len(childSegments) < len(parentSegments) {
		return fmt.Errorf("权限越界：路径范围 %q 比父路径范围 %q 宽", child, parent)
	}
	for i := range parentSegments {
		if childSegments[i] != parentSegments[i] {
			return fmt.Errorf("权限越界：路径范围 %q 不在父路径范围 %q 内", child, parent)
		}
	}
	return nil
}

func cloneCapability(c Capability) Capability {
	c.kinds = cloneKinds(c.kinds)
	c.opts = cloneAuthOptions(c.opts)
	return c
}

func removeKind(kinds []Kind, remove Kind) []Kind {
	if len(kinds) == 0 {
		return kinds
	}
	kept := make([]Kind, 0, len(kinds))
	for _, kind := range kinds {
		if kind != remove {
			kept = append(kept, kind)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

func cloneKinds(kinds []Kind) []Kind {
	if kinds == nil {
		return nil
	}
	cloned := make([]Kind, len(kinds))
	copy(cloned, kinds)
	return cloned
}

func cloneAuthOptions(opts auth.Options) auth.Options {
	return auth.Options{
		Read:     cloneStrings(opts.Read),
		Write:    cloneStrings(opts.Write),
		Exec:     cloneStrings(opts.Exec),
		Net:      opts.Net,
		MaxBytes: opts.MaxBytes,
		MaxAtoms: opts.MaxAtoms,
	}
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}

func writeDigestString(w hash.Hash, value string) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	w.Write(size[:])
	w.Write([]byte(value))
}

func writeDigestInt(w hash.Hash, value int64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(value))
	w.Write(buf[:])
}
