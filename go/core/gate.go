package core

import (
	"regexp"
	"unicode/utf8"
)

// 注册门槛：核心唯一做的事就是「拒绝」。
//
// 缺效应类、缺断言、缺预算、缺权限、写缺重建手段——任一项，能力装不进来。
// 这是运行期之前发生的事，所以它不是错误处理，是「这个能力不存在」。

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]*$`)

// Gate 校验合同。它是纯函数集合，不持有状态——方便直接拿去做性质测试。
type Gate struct{}

// NewGate 造一个门槛。
func NewGate() *Gate { return &Gate{} }

func (g *Gate) refusals(c Contract) []Refusal {
	var out []Refusal

	// —— 形状 ——
	if c.Name == "" {
		out = append(out, Refusal{"name_required", "name", "能力必须有名字"})
	} else if !namePattern.MatchString(c.Name) {
		out = append(out, Refusal{"name_pattern", "name", "名字要匹配 ^[a-z][a-z0-9_.-]*$"})
	}
	if c.Version == "" {
		out = append(out, Refusal{"version_required", "version", "能力必须有版本"})
	}
	switch c.Effect {
	case Pure, Read, Write, Irreversible:
	default:
		out = append(out, Refusal{"effect_required", "effect", "必须声明副作用类别"})
	}
	if c.Perm.Action == "" {
		out = append(out, Refusal{"permission_required", "permission", "必须声明最小权限"})
	}
	if len(c.Assert) == 0 {
		out = append(out, Refusal{"assert_required", "assert", "撤销后要重算什么，必须声明；空等于没有判据"})
	}
	if c.Budget.IsZero() {
		out = append(out, Refusal{"budget_required", "budget", "预算至少给一项；缺省不是无限"})
	}

	// —— 承诺 A：写必须能重建 ——
	//
	// 这里查的不是「有没有逆元」，是「有没有恢复手段」。
	// 逆元不适用时用前像，两者任一即可；都没有就无法重建，装不进来。
	switch c.Effect {
	case Write:
		if !c.Recovery.CanRebuild() {
			out = append(out, Refusal{
				"recovery_required", "recovery",
				"写必须能重建：逆元或前像至少给一个",
			})
		}
	case Irreversible:
		if !c.Recovery.CanRebuild() {
			// 不可逆本身没问题——但那样就没有可重建性，
			// 因为它在构造上就不可能恢复，只能靠记录完整。
			// 所以要求 manifest 至少带 0 项之外的显式恢复声明。
			out = append(out, Refusal{
				"recovery_required_irreversible", "recovery",
				"不可逆写必须至少登记一个可重建对象（哪怕真实值无法恢复）",
			})
		}
		if len(c.Intent) == 0 {
			out = append(out, Refusal{"intent_required", "intent", "不可逆之前必须声明 intent（它会带出去什么）"})
		}
	}

	// —— 名字合法性（避免控制字符混进记录 id） ——
	if !utf8.ValidString(c.Name) {
		out = append(out, Refusal{"name_encoding", "name", "名字必须是合法 UTF-8"})
	}

	return out
}
