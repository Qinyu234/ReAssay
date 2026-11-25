package agent

import (
	"strings"
	"testing"
)

func _ra13faef42RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra13faef42Loop)
	if !_ra13faef42LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra13faef42LoopMatches(signal _ra13faef42Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra13faef42All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra13faef42Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestFormatForModelTruncatedWithoutFile(t *testing.T) {
	__ractx := &_ra62c0c3a2Ctx{v0: t}
	defer func() {
		value := recover()
		_ra62c0c3a2RecoverReturn(value)
	}()
	defer func() {
		_ra62c0c3a2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra62c0c3a2Ctx struct {
	v0     *testing.T
	v1     string
	defers []func()
}

func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Step1() {
	__ractx.v1 = formatForModel(Result{Output: "trailing data", Truncated: true})
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Cond3() bool {
	return !strings.Contains(__ractx.v1, "truncated") || !strings.Contains(__ractx.v1, "tail")
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Step5() {
	__ractx.v0.Fatalf("without a path it should still explain truncation and next steps: %q", __ractx.v1)
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Then4() {
	__ractx._ra62c0c3a2Step5()
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2If2() {
	if __ractx._ra62c0c3a2Cond3() {
		__ractx._ra62c0c3a2Then4()
	}
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Cond7() bool {
	return strings.Contains(__ractx.v1, "out-") || strings.Contains(__ractx.v1, ".log")
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Step9() {
	__ractx.v0.Fatalf("note must not contain a spill file name: %q", __ractx.v1)
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2Then8() {
	__ractx._ra62c0c3a2Step9()
}
func (__ractx *_ra62c0c3a2Ctx) _ra62c0c3a2If6() {
	if __ractx._ra62c0c3a2Cond7() {
		__ractx._ra62c0c3a2Then8()
	}
}
func (__ractx *_ra62c0c3a2Ctx) execute() {
	__ractx._ra62c0c3a2Step1()
	__ractx._ra62c0c3a2If2()
	__ractx._ra62c0c3a2If6()
}

var _ra62c0c3a2Return = &struct{}{}

type _ra62c0c3a2Loop struct {
	id        int
	breakLoop bool
}
