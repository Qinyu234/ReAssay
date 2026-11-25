package world

import "errors"

func (__ractx *_raf68e88caCtx) _raf68e88caIf2() {
	__ractx._raf68e88caIfInit4()
	if __ractx._raf68e88caCond3() {
		__ractx._raf68e88caThen5()
	}
}
func (__ractx *_raf68e88caCtx) _raf68e88caCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf68e88caCtx) _raf68e88caIfInit9() {
	__ractx.v3 = __ractx.v1.CreateDir("d")
}
func (__ractx *_raf68e88caCtx) _raf68e88caStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raf68e88caCtx) _raf68e88caThen10() {
	__ractx._raf68e88caStep11()
}
func (__ractx *_raf68e88caCtx) _raf68e88caIf7() {
	__ractx._raf68e88caIfInit9()
	if __ractx._raf68e88caCond8() {
		__ractx._raf68e88caThen10()
	}
}
func (__ractx *_raf68e88caCtx) _raf68e88caCond13() bool {
	return !errors.Is(__ractx.v4, ErrRenameTargetExists)
}
func (__ractx *_raf68e88caCtx) _raf68e88caIfInit14() {
	__ractx.v4 = __ractx.v1.Rename("a.txt", "d")
}
func (__ractx *_raf68e88caCtx) _raf68e88caStep16() {
	__ractx.v0.Fatalf("mv onto directory = %v, want ErrRenameTargetExists", __ractx.v4)
}
func (__ractx *_raf68e88caCtx) _raf68e88caThen15() {
	__ractx._raf68e88caStep16()
}
func (__ractx *_raf68e88caCtx) _raf68e88caIf12() {
	__ractx._raf68e88caIfInit14()
	if __ractx._raf68e88caCond13() {
		__ractx._raf68e88caThen15()
	}
}
func (__ractx *_raf68e88caCtx) _raf68e88caCond18() bool {
	return __ractx.v6 != nil || __ractx.v5 != "a"
}
func (__ractx *_raf68e88caCtx) _raf68e88caIfInit19() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Read("a.txt")
}
func (__ractx *_raf68e88caCtx) _raf68e88caStep21() {
	__ractx.v0.Fatalf("source after failed mv = %q, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_raf68e88caCtx) _raf68e88caThen20() {
	__ractx._raf68e88caStep21()
}
func (__ractx *_raf68e88caCtx) _raf68e88caIf17() {
	__ractx._raf68e88caIfInit19()
	if __ractx._raf68e88caCond18() {
		__ractx._raf68e88caThen20()
	}
}
func (__ractx *_raf68e88caCtx) execute() {
	__ractx._raf68e88caStep1()
	__ractx._raf68e88caIf2()
	__ractx._raf68e88caIf7()
	__ractx._raf68e88caIf12()
	__ractx._raf68e88caIf17()
}

var _raf68e88caReturn = &struct{}{}

type _raf68e88caLoop struct {
	id        int
	breakLoop bool
}

func _raf68e88caRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
