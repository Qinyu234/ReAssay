package scheduler

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func _raa0abdcd6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa0abdcd6Loop)
	if !_raa0abdcd6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa0abdcd6LoopMatches(signal _raa0abdcd6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa0abdcd6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa0abdcd6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCapOutputTruncatesOnUTF8Boundary(t *testing.T) {
	__ractx := &_ra703bb795Ctx{v0: t}
	defer func() {
		value := recover()
		_ra703bb795RecoverReturn(value)
	}()
	defer func() {
		_ra703bb795RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra703bb795Ctx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     string
	defers []func()
}

func (__ractx *_ra703bb795Ctx) _ra703bb795Step1() {
	__ractx.v1 = strings.Repeat("é", 8)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step2() {
	__ractx.v2 = CapOutput(__ractx.v1, 5)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Cond4() bool {
	return !utf8.ValidString(__ractx.v2)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step6() {
	__ractx.v0.Fatalf("capped output is not valid UTF-8: %q", __ractx.v2)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Then5() {
	__ractx._ra703bb795Step6()
}
func (__ractx *_ra703bb795Ctx) _ra703bb795If3() {
	if __ractx._ra703bb795Cond4() {
		__ractx._ra703bb795Then5()
	}
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step7() {
	__ractx.v3 = strings.SplitN(__ractx.v2, "\n", 2)[0]
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Cond9() bool {
	return __ractx.v3 != strings.Repeat("é", 2)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step11() {
	__ractx.v0.Fatalf("prefix = %q, want two complete é characters", __ractx.v3)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Then10() {
	__ractx._ra703bb795Step11()
}
func (__ractx *_ra703bb795Ctx) _ra703bb795If8() {
	if __ractx._ra703bb795Cond9() {
		__ractx._ra703bb795Then10()
	}
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Cond13() bool {
	return len(__ractx.v3) > 5
}
