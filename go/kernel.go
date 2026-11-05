// 内核的数据形状：快照、工具、观察、授权、事件。
//
// 这里的每一条都是**判据的载体**，不是方便的容器：
//   - Snapshot  指认一帧世界，id 由内容算出（H3）；
//   - Tool      只认"见过什么字节 → 产出什么字节"，因此换工具是唯一变量；
//   - Grant     版本 / 时间段 / 时间因果三条独立判（H2）；
//   - Event     起点 0 + 相对增量，拍与时间只是驱动轴。
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// ---------- 快照 ----------

// SnapshotID 由父帧 + 文件表算出。**不含时钟**：同样的父帧与同样的内容，
// 永远是同一个 id——否则"可指认"就退化成"可编号"。
func SnapshotID(parent string, files map[string]string) string {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	digest := sha256.New()
	digest.Write([]byte("reassay/snapshot/v1\n"))
	digest.Write([]byte(parent))
	digest.Write([]byte{'\n'})
	for _, key := range keys {
		digest.Write([]byte(key))
		digest.Write([]byte{'='})
		digest.Write([]byte(files[key]))
		digest.Write([]byte{'\n'})
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// DeltaID 由父帧 + 两列 diff + 指令文本算出。帧 id 不再依赖全量文件表：
// 同一个父帧、同一对 forward/backward、同一条指令，永远是同一个 id。
// Backward 也进指纹——逆元不同就是不同的动作，不能只凭 forward 判等。
func DeltaID(parent string, forward, backward []Change, instruction string) string {
	digest := sha256.New()
	digest.Write([]byte("reassay/frame/v2\n"))
	digest.Write([]byte(parent))
	digest.Write([]byte{'\n'})
	digest.Write([]byte(instruction))
	digest.Write([]byte{'\n'})
	write := func(tag byte, c Change) {
		digest.Write([]byte{tag})
		digest.Write([]byte(c.Path))
		digest.Write([]byte{0})
		digest.Write([]byte(c.Before))
		digest.Write([]byte{0})
		digest.Write([]byte(c.After))
		digest.Write([]byte{'\n'})
	}
	for _, c := range forward {
		write('F', c)
	}
	for _, c := range backward {
		write('B', c)
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// ShortID 只用于显示。判定一律用全长 id，短号会撞。
func ShortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:12]
}

// ---------- 工具 ----------

// Tool 是**纯函数**：给一段观察到的字节，产出它这一段的结果。
//
// 这样定义是有意的：换工具时唯一变化的就是这个函数，输入由内核钉住，
// 于是两臂之间的差只可能来自工具本身。真实工具会碰文件系统、网络、模型；
// 那些副作用属于"取观察"那一步，不属于"换的变量"。
type Tool interface {
	Name() string
	Capability() string
	Run(in []byte) ([]byte, error)
}

// ---------- 观察与输入 ----------

// Observation 是配对的最小单元：同一个 key，一进一出两个 blob。
//
// `In` 是**当时看到的字节**，`Out` 是**当时产出的字节**。replay 拿这两个
// 当既定事实；explore 只沿用 `In` 的取法（重新取），`Out` 重新算。
type Observation struct {
	Key string `json:"key"`
	In  string `json:"in"`
	Out string `json:"out,omitempty"`
}

// 输入来源。**只有两种，且不许混**（F4）：一次回测里两臂必须看同一份输入，
// 而这份输入要么整份来自记录，要么整份现取。
const (
	OriginPin     = "pin"     // 沿用父线那一份观察
	OriginAcquire = "acquire" // 重新取
)

// InputSet 是一次回测冻结下来的输入集。`Origin` 是它的出处，不是装饰：
// 报告里必须能回答"这次比较的输入是从记录来的，还是刚刚取的"。
type InputSet struct {
	Origin string        `json:"origin"`
	Obs    []Observation `json:"obs"`
}

// Keys 按原顺序返回逻辑键。
func (s InputSet) Keys() []string {
	keys := make([]string, 0, len(s.Obs))
	for _, observation := range s.Obs {
		keys = append(keys, observation.Key)
	}
	return keys
}

// ---------- 模式 ----------

// Mode 决定输入从哪来。
//
//	replay  输入整份来自父线记录；工具不许改历史，任何差异都是"不可复现"。
//	explore 输入现取一次后冻结；两臂看同一份新输入，换的只有工具。
type Mode string

const (
	ModeReplay  Mode = "replay"
	ModeExplore Mode = "explore"
)

func ParseMode(value string) (Mode, error) {
	switch Mode(value) {
	case ModeReplay:
		return ModeReplay, nil
	case ModeExplore:
		return ModeExplore, nil
	default:
		return "", fmt.Errorf("%w: %q is neither replay nor explore", ErrUnsupported, value)
	}
}

// Origin 是这种模式唯一允许的输入出处。
func (m Mode) Origin() string {
	if m == ModeReplay {
		return OriginPin
	}
	return OriginAcquire
}

// ---------- 授权 ----------

// Denial 是拒绝的理由。分开命名而不是一句话：拒绝理由要能被机器判，
// 否则"为什么被拒"只能靠读日志。
type Denial string

const (
	DenialNoGrant    Denial = "no_grant"
	DenialNotYet     Denial = "not_yet"
	DenialExpired    Denial = "expired"
	DenialNotCausal  Denial = "not_causal"
	DenialApprover   Denial = "no_approver"
)

// Grant 是一条授权。**默认拒绝**：没有这条，任何动作都做不了。
type Grant struct {
	V          int      `json:"v"`
	Kind       string   `json:"kind"`
	GrantID    string   `json:"grant_id"`
	Capability string   `json:"capability"`
	Version    string   `json:"version"`
	Paths      []string `json:"paths,omitempty"`
	IssuedBy   string   `json:"issued_by"`
	IssuedAt   int64    `json:"issued_at"`
	ExpiresAt  int64    `json:"expires_at"`
	RevokedAt  int64    `json:"revoked_at,omitempty"`
}

// Denied 是带理由的拒绝。调用方据此决定能不能继续。
type Denied struct {
	Denial Denial
	Detail string
}

func (d Denied) Error() string {
	return fmt.Sprintf("%s: %s", d.Denial, d.Detail)
}

func deny(code Denial, format string, args ...any) error {
	return Denied{Denial: code, Detail: fmt.Sprintf(format, args...)}
}

// Authorize 判三件事，**分别判、分别报**：
//
//	版本   —— 覆盖 write@1 的授权不覆盖 write@2；换工具必须换授权。
//	时间段 —— [issued_at, expires_at) 半开；太早是 not_yet，太晚是 expired。
//	因果   —— 签发于某帧之后的授权，解释不了那一帧（先批后做，不能反过来）。
func (g Grant) Authorize(tool Tool, checkpointAt, at int64) error {
	if g.RevokedAt != 0 && at >= g.RevokedAt {
		return deny(DenialExpired, "grant %s revoked at %d", g.GrantID, g.RevokedAt)
	}
	if g.Capability != tool.Capability() {
		return deny(DenialNoGrant, "grant covers capability %q, tool is %q", g.Capability, tool.Capability())
	}
	if g.Version != tool.Name() {
		return deny(DenialNoGrant, "grant covers %s, tool is %s", g.Version, tool.Name())
	}
	if g.IssuedBy == "" {
		return deny(DenialApprover, "a new implementation needs an approver")
	}
	if at < g.IssuedAt {
		return deny(DenialNotYet, "grant is effective from %d, asked at %d", g.IssuedAt, at)
	}
	if g.ExpiresAt != 0 && at >= g.ExpiresAt {
		return deny(DenialExpired, "grant expired at %d, asked at %d", g.ExpiresAt, at)
	}
	if g.IssuedAt > checkpointAt {
		return deny(DenialNotCausal, "grant issued at %d, but the checkpoint it would explain is %d", g.IssuedAt, checkpointAt)
	}
	return nil
}

// Authorizer 按主体查出可用授权。当前只有一条主体（本地单用户），
// 但接缝留在这里：授权判定从不看目标，只看主体 + 能力 + 时间。
type Authorizer struct {
	grants []Grant
}

func NewAuthorizer(grants []Grant) *Authorizer { return &Authorizer{grants: grants} }

// Permit 返回第一条放行的授权；一条都没有就返回最具体的那条拒绝。
func (a *Authorizer) Permit(tool Tool, checkpointAt, at int64) (Grant, error) {
	var last error
	for _, grant := range a.grants {
		if err := grant.Authorize(tool, checkpointAt, at); err != nil {
			last = err
			continue
		}
		return grant, nil
	}
	if last == nil {
		return Grant{}, deny(DenialNoGrant, "no grant for %s", tool.Name())
	}
	return Grant{}, last
}

// ---------- 事件 ----------

// Event 是虚拟发射器的一条。`Origin` 恒为 0（这次运行的起点），
// `Delta` 是相对上一个起点的增量——拍号由外部驱动，事件不自己数时间。
type Event struct {
	Origin  int    `json:"origin"`
	Delta   int    `json:"delta"`
	Kind    string `json:"kind"`
	Payload string `json:"payload"`
}

// Emitter 只追加事件，不改已发出的。
type Emitter struct{ events []Event }

func (e *Emitter) Raise(delta int, kind, payload string) {
	e.events = append(e.events, Event{Origin: 0, Delta: delta, Kind: kind, Payload: payload})
}

func (e *Emitter) Events() []Event {
	return append([]Event(nil), e.events...)
}

func (e *Emitter) Counts() map[string]int {
	counts := make(map[string]int, len(e.events))
	for _, event := range e.events {
		counts[event.Kind]++
	}
	return counts
}

// ---------- 手写的小工具 ----------

// preview 给报告里的 diff 行配一段可读文本。**只用于显示**：
// 判定一律用 blob id 比，不用文本比——文本会被编码与换行悄悄改掉。
func preview(store *Store, id string) string {
	if id == "" {
		return ""
	}
	b, err := store.Get(id)
	if err != nil {
		return "<" + err.Error() + ">"
	}
	const limit = 240
	if len(b) > limit {
		return string(b[:limit]) + "…"
	}
	return string(b)
}

// sortedKeys 让报告顺序稳定。
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// normalizePath 把逻辑键收成统一形状：正斜杠、无前导 ./。
func normalizePath(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	path = strings.TrimPrefix(path, "./")
	return path
}
