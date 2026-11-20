package core

import (
	"errors"
	"fmt"
	"sort"
)

// 合同：能力在注册期提交的声明。声明即门槛——缺项不是运行期报错，是装不进来。
//
// 这里没有 inverse 的类型约束。Go 表达不了「逆元类型必须匹配正元」，
// 所以承诺 A 改从**记录形状**上落实：一条写记录必须能重建，
// 而「能重建」的证据是它自带恢复数据（前像或逆元），不是它声明了一个函数。

// Effect 是副作用的类别。
type Effect string

const (
	Pure         Effect = "pure"
	Read         Effect = "read"
	Write        Effect = "write"
	Irreversible Effect = "irreversible"
)

// Budget 是预算。零值不是「无限」，是「没说」——gate 会拒。
type Budget struct {
	Money *float64
	MS    *int64
	Bytes *int64
	Calls *int64
}

// IsZero 表示一项预算都没给。
func (b Budget) IsZero() bool {
	return b.Money == nil && b.MS == nil && b.Bytes == nil && b.Calls == nil
}

// Permission 是这项能力最小需要的权限。
type Permission struct {
	Action string
	Path   string
}

// Recovery 是承诺 A 的落点：一条写记录怎么回到写之前。
//
// 只要求「手段存在且随记录保存」，不要求手段是逆元。
// 有逆元的操作填 Inverse；只存前像的重写操作填 Prior。
// 两者都没有的写不进来——不是因为它不优雅，是因为它无法重建。
type Recovery struct {
	// Inverse 是逆元的名字/引用。适用时才填，且由实现自行判断适用性。
	Inverse string
	// Prior 是前像。逆元不适用时的兜底，两者至少一个。
	Prior []byte
}

// CanRebuild 是承诺 A 的唯一判据入口。
func (r Recovery) CanRebuild() bool {
	return r.Inverse != "" || len(r.Prior) > 0
}

// Contract 是一项能力的声明。
type Contract struct {
	Name    string
	Version string
	Effect  Effect
	// Assert 是撤销后要重算什么。空 Map 等于没有判据，gate 会拒。
	Assert map[string]bool
	Budget Budget
	Perm   Permission
	// Recovery 只在 Write 时必需；Irreversible 必须**没有**它（见 gate）。
	Recovery Recovery
	// Intent 只在 Irreversible 时必需：说明它不可逆，以及它带出去什么。
	Intent []string
}

// Registered 是校验通过后的合同。只有 gate 能造出它。
type Registered struct {
	Contract Contract
}

// Refusal 是一条拒绝理由。拒绝要指到字段，不能只说不行。
type Refusal struct {
	Code    string
	Field   string
	Message string
}

func (r Refusal) String() string {
	return fmt.Sprintf("%s %s", r.Field, r.Message)
}

// RegistrationRefused 是注册期拒绝。它不是一个错误值，是一个能力没装进来。
type RegistrationRefused struct {
	Name     string
	Refusals []Refusal
}

func (e *RegistrationRefused) Error() string {
	out := "registration refused: " + e.Name
	for _, r := range e.Refusals {
		out += "; " + r.String()
	}
	return out
}

// ErrNotRegistered 表示调用了没装进来的能力。
var ErrNotRegistered = errors.New("capability not registered")

// Registry 是多版本共存的注册表：旧记录用旧版本重放，新记录用新版本。
type Registry struct {
	table   map[string]Registered
	byName  map[string][]string
	gate    *Gate
}

// NewRegistry 造一个空注册表。
func NewRegistry(g *Gate) *Registry {
	return &Registry{table: map[string]Registered{}, byName: map[string][]string{}, gate: g}
}

func key(name, version string) string { return name + "@" + version }

// Register 校验并装入。失败返回 *RegistrationRefused。
func (reg *Registry) Register(c Contract) (*Registered, error) {
	refusals := reg.gate.refusals(c)
	if existing, ok := reg.table[key(c.Name, c.Version)]; ok {
		_ = existing
		refusals = append(refusals, Refusal{
			Code:    "duplicate",
			Field:   "version",
			Message: key(c.Name, c.Version) + " 已注册；改实现要升版本",
		})
	}
	if len(refusals) > 0 {
		return nil, &RegistrationRefused{Name: c.Name, Refusals: refusals}
	}

	r := Registered{Contract: c}
	reg.table[key(c.Name, c.Version)] = r
	reg.byName[c.Name] = append(reg.byName[c.Name], c.Version)
	return &r, nil
}

// Get 取一个已注册版本。
func (reg *Registry) Get(name, version string) (*Registered, bool) {
	r, ok := reg.table[key(name, version)]
	if !ok {
		return nil, false
	}
	return &r, true
}

// Versions 是一个能力的全部已注册版本，升序。
func (reg *Registry) Versions(name string) []string {
	out := append([]string(nil), reg.byName[name]...)
	sort.Strings(out)
	return out
}
