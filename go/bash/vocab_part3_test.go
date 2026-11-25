package bash

import (
	"reassay/world"
	"testing"
)

func _ra85bc878eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra85bc878eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestVocabularyIsDocumented(t *testing.T) {
	__ractx := &_ra10a48f34Ctx{v0: t}
	defer func() {
		value := recover()
		_ra10a48f34RecoverReturn(value)
	}()
	defer func() {
		_ra10a48f34RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra10a48f34Ctx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     string
	v4     string
	v5     world.Kind
	defers []func()
	t7     []string
	t8     []string
	t9     []string
	t10    []world.Kind
}

func (__ractx *_ra10a48f34Ctx) _ra10a48f34Step1() {
	__ractx.v1 = semanticsDoc(__ractx.v0)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34RangeValue3() {
	__ractx.t7 = Verbs()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Cond6() bool {
	return !documented(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Step8() {
	__ractx.v0.Errorf("verb %s is not documented in docs/ARCHITECTURE.md", __ractx.v2)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Then7() {
	__ractx._ra10a48f34Step8()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34If5() {
	if __ractx._ra10a48f34Cond6() {
		__ractx._ra10a48f34Then7()
	}
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Loop4() {
	__ractx._ra10a48f34If5()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Range2() {
	__ractx._ra10a48f34RangeValue3()
	for _, __ractx.v2 = range __ractx.t7 {
		if _ra10a48f34RunLoop(1, func() {
			__ractx._ra10a48f34Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34RangeValue10() {
	__ractx.t8 = PipeVerbs()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Cond13() bool {
	return !documented(__ractx.v1, __ractx.v3)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Step15() {
	__ractx.v0.Errorf("pipe verb %s is not documented in docs/ARCHITECTURE.md", __ractx.v3)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Then14() {
	__ractx._ra10a48f34Step15()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34If12() {
	if __ractx._ra10a48f34Cond13() {
		__ractx._ra10a48f34Then14()
	}
}
