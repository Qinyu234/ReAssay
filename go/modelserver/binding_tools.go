package modelserver

import "reassay/configuration"

func selectTools(tools []Tool, revision configuration.Revision) []Tool {
	if hasPersonaBinding(revision) {
		return tools
	}
	return filterTools(tools, revision)
}
func filterTools(tools []Tool, revision configuration.Revision) []Tool {
	selected := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		if hasToolComponent(revision, tool.Name) {
			selected = append(selected, tool)
		}
	}
	return selected
}
func unavailableTools(tools []Tool, revision configuration.Revision) []string {
	if hasPersonaBinding(revision) {
		return []string{}
	}
	return missingTools(tools, revision)
}
func missingTools(tools []Tool, revision configuration.Revision) (result1 []string) {
	__ractx := &_ra728a1f95Ctx{v0: tools, v1: revision}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra728a1f95RecoverReturn(value)
	}()
	defer func() {
		_ra728a1f95RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra728a1f95Ctx struct {
	v0     []Tool
	v1     configuration.Revision
	t2     []string
	v3     map[string]bool
	v4     Tool
	v5     map[string]bool
	v6     []string
	v7     configuration.Component
	defers []func()
	t9     []Tool
	t10    []configuration.Component
}

func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step1() {
	__ractx.v3 = map[string]bool{}
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95RangeValue3() {
	__ractx.t9 = __ractx.v0
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step5() {
	__ractx.v3[__ractx.v4.Name] = true
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Loop4() {
	__ractx._ra728a1f95Step5()
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Range2() {
	__ractx._ra728a1f95RangeValue3()
	for _, __ractx.v4 = range __ractx.t9 {
		if _ra728a1f95RunLoop(1, func() {
			__ractx._ra728a1f95Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step6() {
	__ractx.v5 = map[string]bool{}
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step7() {
	__ractx.v6 = make([]string, 0, len(__ractx.v1.Components))
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95RangeValue9() {
	__ractx.t10 = __ractx.v1.Components
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Cond12() bool {
	return componentPending(__ractx.v7, __ractx.v3, __ractx.v5)
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step14() {
	__ractx.v5[__ractx.v7.ID] = true
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Step15() {
	__ractx.v6 = append(__ractx.v6, __ractx.v7.ID)
}
func (__ractx *_ra728a1f95Ctx) _ra728a1f95Then13() {
	__ractx._ra728a1f95Step14()
	__ractx._ra728a1f95Step15()
}
