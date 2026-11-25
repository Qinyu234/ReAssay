package filesystem

import "context"

func (__ractx *_raddc89e1fCtx) _raddc89e1fStep2() {
	__ractx.v4 = __ractx.v1.Edit(context.Background(), "a.txt", "x", "y", "")
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fCond4() bool {
	return __ractx.v4.Err == nil || __ractx.v4.Err.Error() != "edit: old text occurs 2 times in a.txt; make it unique"
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fStep6() {
	__ractx.v0.Fatalf("err = %v", __ractx.v4.Err)
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fThen5() {
	__ractx._raddc89e1fStep6()
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fIf3() {
	if __ractx._raddc89e1fCond4() {
		__ractx._raddc89e1fThen5()
	}
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fCond8() bool {
	return __ractx.v5 != "x x"
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fIfInit9() {
	__ractx.v5, _ = __ractx.v2.Read("a.txt")
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fStep11() {
	__ractx.v0.Fatalf("content was modified: %q", __ractx.v5)
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fThen10() {
	__ractx._raddc89e1fStep11()
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fIf7() {
	__ractx._raddc89e1fIfInit9()
	if __ractx._raddc89e1fCond8() {
		__ractx._raddc89e1fThen10()
	}
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fCond13() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fIfInit14() {
	__ractx.v6, _ = __ractx.v3.Records()
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fStep16() {
	__ractx.v0.Fatalf("must not enter the chain: %d records", len(__ractx.v6))
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fThen15() {
	__ractx._raddc89e1fStep16()
}
func (__ractx *_raddc89e1fCtx) _raddc89e1fIf12() {
	__ractx._raddc89e1fIfInit14()
	if __ractx._raddc89e1fCond13() {
		__ractx._raddc89e1fThen15()
	}
}
func (__ractx *_raddc89e1fCtx) execute() {
	__ractx._raddc89e1fStep1()
	__ractx._raddc89e1fStep2()
	__ractx._raddc89e1fIf3()
	__ractx._raddc89e1fIf7()
	__ractx._raddc89e1fIf12()
}

var _raddc89e1fReturn = &struct{}{}

type _raddc89e1fLoop struct {
	id        int
	breakLoop bool
}

func _raddc89e1fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raddc89e1fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raddc89e1fReturn {
		panic(value)
	}
}
