package configuration_test

import "strings"

func (__ractx *_rae4869d87Ctx) _rae4869d87Step6() {
	__ractx.v0.Fatalf("identical content produced different digests: %s and %s", __ractx.v1, __ractx.v2)
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Then5() {
	__ractx._rae4869d87Step6()
}
func (__ractx *_rae4869d87Ctx) _rae4869d87If3() {
	if __ractx._rae4869d87Cond4() {
		__ractx._rae4869d87Then5()
	}
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Cond8() bool {
	return len(__ractx.v1) != 64
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Step10() {
	__ractx.v0.Fatalf("digest length = %d, want 64: %s", len(__ractx.v1), __ractx.v1)
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Then9() {
	__ractx._rae4869d87Step10()
}
func (__ractx *_rae4869d87Ctx) _rae4869d87If7() {
	if __ractx._rae4869d87Cond8() {
		__ractx._rae4869d87Then9()
	}
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Cond12() bool {
	return __ractx.v1 != strings.ToLower(__ractx.v1)
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Step14() {
	__ractx.v0.Fatalf("digest is not lowercase hexadecimal: %s", __ractx.v1)
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Then13() {
	__ractx._rae4869d87Step14()
}
func (__ractx *_rae4869d87Ctx) _rae4869d87If11() {
	if __ractx._rae4869d87Cond12() {
		__ractx._rae4869d87Then13()
	}
}
func (__ractx *_rae4869d87Ctx) execute() {
	__ractx._rae4869d87Step1()
	__ractx._rae4869d87Step2()
	__ractx._rae4869d87If3()
	__ractx._rae4869d87If7()
	__ractx._rae4869d87If11()
}

var _rae4869d87Return = &struct{}{}

type _rae4869d87Loop struct {
	id        int
	breakLoop bool
}

func _rae4869d87RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae4869d87RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae4869d87Return {
		panic(value)
	}
}
func _rae4869d87RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae4869d87RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae4869d87RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae4869d87Loop)
	if !_rae4869d87LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae4869d87LoopMatches(signal _rae4869d87Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
