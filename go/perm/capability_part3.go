package perm

import "fmt"

type _ra3108d118Ctx struct {
	v0     Capability
	v1     Kind
	v2     Scope
	t3     error
	v4     Scope
	v5     error
	defers []func()
}

func (__ractx *_ra3108d118Ctx) _ra3108d118Cond2() bool {
	return !knownKind(__ractx.v1)
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Then3() {
	{
		__ractx.t3 = fmt.Errorf("denied: unknown permission kind %q", __ractx.v1)
		panic(_ra3108d118Return)
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118If1() {
	if __ractx._ra3108d118Cond2() {
		__ractx._ra3108d118Then3()
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Step4() {
	__ractx.v4, __ractx.v5 = normalizeScope(__ractx.v2)
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Then7() {
	{
		__ractx.t3 = __ractx.v5
		panic(_ra3108d118Return)
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118If5() {
	if __ractx._ra3108d118Cond6() {
		__ractx._ra3108d118Then7()
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Cond9() bool {
	return !__ractx.v0.hasKind(__ractx.v1)
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Then10() {
	{
		__ractx.t3 = fmt.Errorf("denied %s: the capability does not have this permission", __ractx.v1)
		panic(_ra3108d118Return)
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118If8() {
	if __ractx._ra3108d118Cond9() {
		__ractx._ra3108d118Then10()
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Cond12() bool {
	return __ractx.v1 == KindDelegate && !__ractx.v0.delegate
}
func (__ractx *_ra3108d118Ctx) _ra3108d118Then13() {
	{
		__ractx.t3 = fmt.Errorf("denied delegate: the capability is not delegable")
		panic(_ra3108d118Return)
	}
}
func (__ractx *_ra3108d118Ctx) _ra3108d118If11() {
	if __ractx._ra3108d118Cond12() {
		__ractx._ra3108d118Then13()
	}
}
func (__ractx *_ra3108d118Ctx) execute() {
	__ractx._ra3108d118If1()
	__ractx._ra3108d118Step4()
	__ractx._ra3108d118If5()
	__ractx._ra3108d118If8()
	__ractx._ra3108d118If11()
	{
		__ractx.t3 = scopeWithin(__ractx.v0.scope, __ractx.v4)
		panic(_ra3108d118Return)
	}
}

var _ra3108d118Return = &struct{}{}

type _ra3108d118Loop struct {
	id        int
	breakLoop bool
}

func _ra3108d118RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
