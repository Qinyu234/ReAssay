package codemode

import (
	"strings"
	"testing"
)

func _ra65e486b3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra65e486b3Loop)
	if !_ra65e486b3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra65e486b3LoopMatches(signal _ra65e486b3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra65e486b3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra65e486b3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCompileRejectsMissingPrincipalAndInvalidSource(t *testing.T) {
	__ractx := &_ra8459ef59Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8459ef59RecoverReturn(value)
	}()
	defer func() {
		_ra8459ef59RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8459ef59Ctx struct {
	v0     *testing.T
	v1     error
	v2     error
	v3     error
	defers []func()
}

func (__ractx *_ra8459ef59Ctx) _ra8459ef59Cond2() bool {
	return __ractx.v1 == nil || !strings.Contains(__ractx.v1.Error(), "user_id")
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59IfInit3() {
	_, __ractx.v1 = Compile(" ", "echo hi")
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Step5() {
	__ractx.v0.Fatalf("missing principal error = %v", __ractx.v1)
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Then4() {
	__ractx._ra8459ef59Step5()
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59If1() {
	__ractx._ra8459ef59IfInit3()
	if __ractx._ra8459ef59Cond2() {
		__ractx._ra8459ef59Then4()
	}
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Cond7() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59IfInit8() {
	_, __ractx.v2 = Compile("user-1", "echo hi &&")
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Step10() {
	__ractx.v0.Fatal("invalid source compiled successfully")
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Then9() {
	__ractx._ra8459ef59Step10()
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59If6() {
	__ractx._ra8459ef59IfInit8()
	if __ractx._ra8459ef59Cond7() {
		__ractx._ra8459ef59Then9()
	}
}
func (__ractx *_ra8459ef59Ctx) _ra8459ef59Cond12() bool {
	return __ractx.v3 == nil
}
