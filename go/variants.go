// 变体表：**代码里的闭表，不是可扩展的注册入口。**
//
// 这张表就是"参数空间"的全部。表外的东西一律拒绝——不是保守，是安全边界：
// 如果 HTTP 能按名字加载任意实现，那条路由就是远程代码执行。
//
// 一个变体 = 同能力的另一个版本 + 一行"改了什么"。行里写不清的改动不配进表：
// 说不清改了什么，diff 出来了也归因不了。
package main

import (
	"fmt"
	"strings"
)

// Variant 是表里的一行。
type Variant struct {
	Name       string // 版本标识，同时是授权里要匹配的那个字符串
	Capability string // 同一个能力下才有"换一个变量"可言
	Documented string // 改了什么，一行说完
	build      func() Tool
}

// Build 造一个实例。表外无法构造，因为 `build` 不导出。
func (v Variant) Build() Tool { return v.build() }

// 能力名。当前只有读：执行类与写类都不在这版范围里。
const CapabilityRead = "read"

// variants 是**闭表**。加一行 = 改代码 + 重新构建，不提供运行时注册。
var variants = []Variant{
	{
		Name:       "read@1",
		Capability: CapabilityRead,
		Documented: "returns the observed bytes verbatim, with a v1 prefix. The baseline.",
		build:      func() Tool { return readEcho{} },
	},
	{
		Name:       "read@2",
		Capability: CapabilityRead,
		Documented: "returns the observed bytes upper-cased, with a v2 prefix. One variable: case normalisation.",
		build:      func() Tool { return readUpper{} },
	},
	{
		Name:       "read@3",
		Capability: CapabilityRead,
		Documented: "returns the observed bytes trimmed, with a v3 prefix. One variable: leading and trailing whitespace.",
		build:      func() Tool { return readTrim{} },
	},
}

// VariantNames 按表序返回名字，用于列表与错误提示。
func VariantNames() []string {
	names := make([]string, 0, len(variants))
	for _, variant := range variants {
		names = append(names, variant.Name)
	}
	return names
}

// Variants 返回整张表（只读副本足够，表本身不会被改）。
func Variants() []Variant { return append([]Variant(nil), variants...) }

// LookupVariant 是唯一的取法。表外名字 → 明确拒绝，并列出可用项。
func LookupVariant(name string) (Variant, error) {
	for _, variant := range variants {
		if variant.Name == name {
			return variant, nil
		}
	}
	return Variant{}, fmt.Errorf("%w: %q is not in the table (%s)",
		ErrUnknownVar, name, strings.Join(VariantNames(), ", "))
}

// BaselineVariant 是事实臂用的那个版本。replay 的既定事实就是它产出的。
const BaselineVariant = "read@1"

// ---------- 三个实现 ----------
//
// 都是纯函数：同样的输入字节给同样的输出字节。真实读工具会碰磁盘，
// 但"碰磁盘"发生在取观察那一步；这里比的是拿到字节之后怎么处理。

type readEcho struct{}

func (readEcho) Name() string       { return "read@1" }
func (readEcho) Capability() string { return CapabilityRead }
func (readEcho) Run(in []byte) ([]byte, error) {
	return append([]byte("v1:"), in...), nil
}

type readUpper struct{}

func (readUpper) Name() string       { return "read@2" }
func (readUpper) Capability() string { return CapabilityRead }
func (readUpper) Run(in []byte) ([]byte, error) {
	return []byte("v2:" + strings.ToUpper(string(in))), nil
}

type readTrim struct{}

func (readTrim) Name() string       { return "read@3" }
func (readTrim) Capability() string { return CapabilityRead }
func (readTrim) Run(in []byte) ([]byte, error) {
	return []byte("v3:" + strings.TrimSpace(string(in))), nil
}
