package persona

import "testing"

func TestPublishPersonaRevisions(t *testing.T) {
	__ractx := &_ra4e2730ecCtx{v0: t}
	defer func() {
		value := recover()
		_ra4e2730ecRecoverReturn(value)
	}()
	defer func() {
		_ra4e2730ecRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4e2730ecCtx struct {
	v0     *testing.T
	v1     *Catalog
	v2     Persona
	v3     Persona
	v4     error
	v5     Persona
	v6     Persona
	defers []func()
}

func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep1() {
	__ractx.v1, _ = openCatalog(__ractx.v0)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep2() {
	__ractx.v2 = Persona{ID: "custom", Name: "Custom",
		Description: "Test", Prompt: "Confirm the facts first.",
		Skills: []SkillRef{{ID: "explore", Revision: 1}}, Revision: 99}
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep3() {
	__ractx.v3, __ractx.v4 = __ractx.v1.PublishPersona(__ractx.v2, 0)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep7() {
	__ractx.v0.Fatalf("create persona: %v", __ractx.v4)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecThen6() {
	__ractx._ra4e2730ecStep7()
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecIf4() {
	if __ractx._ra4e2730ecCond5() {
		__ractx._ra4e2730ecThen6()
	}
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecCond9() bool {
	return __ractx.v3.Revision != 1
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep11() {
	__ractx.v0.Fatalf("creation should ignore the input revision, got %d", __ractx.v3.Revision)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecThen10() {
	__ractx._ra4e2730ecStep11()
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecIf8() {
	if __ractx._ra4e2730ecCond9() {
		__ractx._ra4e2730ecThen10()
	}
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep12() {
	__ractx.v2.Prompt = "Confirm the facts first, then act."
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep13() {
	__ractx.v5, __ractx.v4 = __ractx.v1.PublishPersona(__ractx.v2, 1)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecCond15() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecStep17() {
	__ractx.v0.Fatalf("update persona: %v", __ractx.v4)
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecThen16() {
	__ractx._ra4e2730ecStep17()
}
func (__ractx *_ra4e2730ecCtx) _ra4e2730ecIf14() {
	if __ractx._ra4e2730ecCond15() {
		__ractx._ra4e2730ecThen16()
	}
}
