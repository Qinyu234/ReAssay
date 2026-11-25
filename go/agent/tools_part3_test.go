package agent

import (
	"reassay/llm"
	"testing"
)

func _rabaa73e74Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestToolsIncludesAllFive(t *testing.T) {
	__ractx := &_ra7a70895eCtx{v0: t}
	defer func() {
		value := recover()
		_ra7a70895eRecoverReturn(value)
	}()
	defer func() {
		_ra7a70895eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7a70895eCtx struct {
	v0     *testing.T
	v1     map[string]bool
	v2     llm.Tool
	v3     string
	defers []func()
	t5     []llm.Tool
	t6     []string
}

func (__ractx *_ra7a70895eCtx) _ra7a70895eStep1() {
	__ractx.v1 = map[string]bool{}
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eRangeValue3() {
	__ractx.t5 = Tools()
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eStep5() {
	__ractx.v1[__ractx.v2.Name] = true
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eLoop4() {
	__ractx._ra7a70895eStep5()
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eRange2() {
	__ractx._ra7a70895eRangeValue3()
	for _, __ractx.v2 = range __ractx.t5 {
		if _ra7a70895eRunLoop(1, func() {
			__ractx._ra7a70895eLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eRangeValue7() {
	__ractx.t6 = []string{"bash", "read", "write", "edit", "todo"}
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eCond10() bool {
	return !__ractx.v1[__ractx.v3]
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eStep12() {
	__ractx.v0.Errorf("missing tool %s: %v", __ractx.v3, __ractx.v1)
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eThen11() {
	__ractx._ra7a70895eStep12()
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eIf9() {
	if __ractx._ra7a70895eCond10() {
		__ractx._ra7a70895eThen11()
	}
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eLoop8() {
	__ractx._ra7a70895eIf9()
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eRange6() {
	__ractx._ra7a70895eRangeValue7()
	for _, __ractx.v3 = range __ractx.t6 {
		if _ra7a70895eRunLoop(2, func() {
			__ractx._ra7a70895eLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eCond14() bool {
	return len(Tools()) != 5
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eStep16() {
	__ractx.v0.Fatalf("expected 5 tools, got %d", len(Tools()))
}
func (__ractx *_ra7a70895eCtx) _ra7a70895eThen15() {
	__ractx._ra7a70895eStep16()
}
