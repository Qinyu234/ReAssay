// 能力注册与分层执行 —— 最小骨架（spec v0.6.2）。
//
// 只搭四样东西，证明架构可成立，不实现执行细节：
//   1. Manifest：T0 原子能力 / T1 工程抽象基底 / T3 事件模板 的统一信封。
//   2. Registry：pre（随代码不可改写）+ user（append-only）两分，合并遇同名冲突报错，
//      绝不静默替换（spec §6 / 用户硬约束）。
//   3. T1 解释器骨架：只做"类型限制 + AOP 鉴权门控"两件事；效应经 T3 发射。
//   4. T3 发射 + 重放：按回溯范围条件化（spec §4.4.1）——task 内不回放、非 task 回放。
//
// T2（WASM 沙箱）首版不含（spec §4.3）。本文件不依赖既有 Journal/Actor，
// 仅复用 package main；接 actor 留给后续实现。
package main

import "fmt"

// ---------- 信任层 ----------

type Tier int

const (
	TierT0 Tier = iota // 原子能力：纯 manifest，从不执行
	TierT1             // 工程抽象基底：组合/条件/for/ref，纯数据
	TierT3             // 事件模板：对世界产生效应
	// T2 首版不含。
)

func (t Tier) String() string {
	switch t {
	case TierT0:
		return "T0"
	case TierT1:
		return "T1"
	case TierT3:
		return "T3"
	}
	return "?"
}

// ---------- Manifest 信封 ----------

// IOSchema 是最小化的类型化 I/O 契约：只记录字段名与类型，用于类型限制。
type IOSchema struct {
	Type       string            // "object"
	Properties map[string]string // 字段 -> 类型（"string"/"number"/...）
	Required   []string
}

// Pred 是 T1 的有限谓词：声明式布尔，作用在已注册输出的字段路径，非代码（spec §4.2）。
type Pred struct {
	Field string // 如 "$.done"
	Op    string // "eq"/"ne"/"gt"/"lt"/"in"
	Value any
}

// Loop 是 T1 的有界迭代原语，对齐 Go/Rust 的 for，非 while-true（spec §4.2）。
type Loop struct {
	Kind  string // "for-each"/"for-count"/"range"
	Over  string // collection 或 count 字段名
	Max   int    // 显式上界
	Sub   []Node
}

// Node 是 T1 图中的一个节点：引用一个已注册能力（T0 或经 ref 的 T1 子组合）。
type Node struct {
	Ref  string   // 指向 Registry 中的 manifest id（含 @vN）
	Out  string   // 本节点输出别名，供下游 edge 引用
	In   []string // 引用的上游输出别名（类型限制的对象）
	IsIO bool     // true = 读写类节点，走 AOP 鉴权门控
	Auth string   // 该节点引用的 auth_ref（I/O 节点用）
}

// Body 按 kind 承载各层字段；未用的字段留零值即可。
type Body struct {
	Kind string // "atomic" | "composite" | "event_template"

	// T0 原子能力
	IO            *IOSchema
	Impl          string   // "builtin:..." | "wasm:sha256:..."
	Determinism   string   // "pure"/"impure"
	SideEffects   []string

	// T1 工程抽象基底
	Graph     []Node
	Preds     map[string]Pred
	Loops     []Loop
	Refs      []string // 引用的 T1 子组合 id

	// T3 事件模板
	Channel       string // "external" | "local"
	Effect        string // "api_call"/"git_push"/"ui"/"fs_write"
	Target        string // 引用的已注册 T0 id（external 必引，不裸 socket）
	PayloadSchema *IOSchema
	AuthRef       string // 指向 user-registry 中用户显式注册的凭证（spec §4.4）
}

type Manifest struct {
	ID              string
	ContractVersion string // semver；id 的 @vN == major
	Store           string // "pre" | "user"
	Signature       string
	Deps            []string
	Body            Body
}

func (m Manifest) Tier() Tier {
	switch m.Body.Kind {
	case "atomic":
		return TierT0
	case "composite":
		return TierT1
	case "event_template":
		return TierT3
	}
	return TierT0
}

// ---------- Registry：pre + user 两分 ----------

type Registry struct {
	pre  map[string]Manifest
	user map[string]Manifest
}

func NewRegistry() *Registry {
	return &Registry{pre: map[string]Manifest{}, user: map[string]Manifest{}}
}

// RegisterPre 注册系统表项（随代码不可改写）。
func (r *Registry) RegisterPre(m Manifest) { r.pre[m.ID] = m }

// RegisterUser 注册用户项（append-only）。同名覆盖或撞 pre 都报错 —— 绝不静默替换。
func (r *Registry) RegisterUser(m Manifest) error {
	if _, inPre := r.pre[m.ID]; inPre {
		return fmt.Errorf("registry: user manifest %q collides with pre-registry (no silent replace)", m.ID)
	}
	if _, exists := r.user[m.ID]; exists {
		return fmt.Errorf("registry: user manifest %q already exists (append-only, no overwrite)", m.ID)
	}
	r.user[m.ID] = m
	return nil
}

// Lookup 解析合并 pre ∪ user；同名冲突报错。
func (r *Registry) Lookup(id string) (Manifest, error) {
	inPre, okPre := r.pre[id]
	inUser, okUser := r.user[id]
	if okPre && okUser {
		return Manifest{}, fmt.Errorf("registry: %q present in both pre and user (conflict, no silent replace)", id)
	}
	if okPre {
		return inPre, nil
	}
	if okUser {
		return inUser, nil
	}
	return Manifest{}, fmt.Errorf("registry: %q not found", id)
}

// All 返回合并视图，遇冲突报错。
func (r *Registry) All() ([]Manifest, error) {
	var out []Manifest
	for _, m := range r.pre {
		if _, clash := r.user[m.ID]; clash {
			return nil, fmt.Errorf("registry: %q collision on merge", m.ID)
		}
		out = append(out, m)
	}
	for _, m := range r.user {
		out = append(out, m)
	}
	return out, nil
}

// ---------- AOP 鉴权门控（接口，避开既有 Authorizer） ----------

type authGate interface {
	PermitIO(capID, authRef string) bool
}

// DenyEvent 记录一次被 AOP 门控拒绝的 I/O（随 journal 可重放，spec §4.2）。
type DenyEvent struct {
	Capability string
	AuthRef    string
	Reason     string
}

// ---------- T1 解释器骨架 ----------

// RunComposite 解析一个 T1 组合并"执行"骨架：
//  1. 类型限制：每个节点引用的能力必须存在于 Registry（未知 ref 直接拒绝）。
//  2. AOP 鉴权：I/O 节点经 gate 检查；拒绝则记 DenyEvent 并中止该路径。
//  3. 效应发射：遇到 T3 节点，记录 EmitEvent（不真发，交给宿主引擎）。
// 不实现真实的节点计算 —— 骨架只验证"组合是否合法 + 门控是否生效"。
func (r *Registry) RunComposite(id string, gate authGate) (emitted []EmitEvent, denies []DenyEvent, err error) {
	m, err := r.Lookup(id)
	if err != nil {
		return nil, nil, err
	}
	if m.Tier() != TierT1 {
		return nil, nil, fmt.Errorf("registry: %q is not a T1 composite", id)
	}
	for _, n := range m.Body.Graph {
		capM, err := r.Lookup(n.Ref)
		if err != nil {
			return nil, nil, fmt.Errorf("registry: type restriction failed: node %q refs unknown %q", n.Out, n.Ref)
		}
		if n.IsIO {
			if !gate.PermitIO(n.Ref, n.Auth) {
				denies = append(denies, DenyEvent{Capability: n.Ref, AuthRef: n.Auth, Reason: "aop auth gate denied"})
				return emitted, denies, nil // AOP 失败即中止整段组合（fail-closed），不发射任何效应
			}
		}
		if capM.Tier() == TierT3 {
			emitted = append(emitted, EmitEvent{
				Template: capM.ID, Channel: capM.Body.Channel,
				Target: capM.Body.Target, AuthRef: capM.Body.AuthRef,
				Scope: "task", // 默认 task 内效应；重放范围由 Replay 决定
			})
		}
	}
	return emitted, denies, nil
}

// ---------- T3 效应 + 范围条件化重放（spec §4.4.1） ----------

type EmitEvent struct {
	Template string
	Channel  string
	Target   string
	AuthRef  string
	Scope    string // "task" | "nontask" —— 标记该效应的回溯归属
}

// Replay 按回溯范围决定 T3 是否重新执行（spec §4.4.1）：
//   - scope == "task"：T3 是动作事件，task 自身回溯内不回放（仅记录，不重发）。
//   - scope == "nontask"：非 task / 非 A/B 选定时间段，回放，重建外部世界发生了什么。
// 记录始终无条件写入（见 Emit）；本函数只决定"是否重新执行"。
func Replay(events []EmitEvent, scope string) (replayed, recordedOnly []EmitEvent) {
	for _, e := range events {
		if scope == "task" {
			recordedOnly = append(recordedOnly, e) // 不重新执行
		} else {
			replayed = append(replayed, e)
		}
	}
	return replayed, recordedOnly
}
