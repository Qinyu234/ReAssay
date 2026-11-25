package modelserver

import (
	"reassay/configuration"
	"strings"
)

func componentPending(component configuration.Component, requested, seen map[string]bool) bool {
	if component.Kind != "tool" {
		return false
	}
	if requested[component.ID] {
		return false
	}
	return !seen[component.ID]
}
func hasPersonaBinding(revision configuration.Revision) (result1 bool) {
	__ractx := &_ra5309f6faCtx{v0: revision}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra5309f6faRecoverReturn(value)
	}()
	defer func() {
		_ra5309f6faRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5309f6faCtx struct {
	v0     configuration.Revision
	t1     bool
	v2     configuration.Component
	defers []func()
	t4     []configuration.Component
}

func (__ractx *_ra5309f6faCtx) _ra5309f6faCond2() bool {
	return strings.TrimSpace(__ractx.v0.Persona) != ""
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faThen3() {
	{
		__ractx.t1 = true
		panic(_ra5309f6faReturn)
	}
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faIf1() {
	if __ractx._ra5309f6faCond2() {
		__ractx._ra5309f6faThen3()
	}
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faRangeValue5() {
	__ractx.t4 = __ractx.v0.Components
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faCond8() bool {
	return personaComponent(__ractx.v2.Kind)
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faThen9() {
	{
		__ractx.t1 = true
		panic(_ra5309f6faReturn)
	}
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faIf7() {
	if __ractx._ra5309f6faCond8() {
		__ractx._ra5309f6faThen9()
	}
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faLoop6() {
	__ractx._ra5309f6faIf7()
}
func (__ractx *_ra5309f6faCtx) _ra5309f6faRange4() {
	__ractx._ra5309f6faRangeValue5()
	for _, __ractx.v2 = range __ractx.t4 {
		if _ra5309f6faRunLoop(1, func() {
			__ractx._ra5309f6faLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra5309f6faCtx) execute() {
	__ractx._ra5309f6faIf1()
	__ractx._ra5309f6faRange4()
	{
		__ractx.t1 = false
		panic(_ra5309f6faReturn)
	}
}

var _ra5309f6faReturn = &struct{}{}

type _ra5309f6faLoop struct {
	id        int
	breakLoop bool
}

func _ra5309f6faRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
