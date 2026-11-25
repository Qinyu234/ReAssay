package filesystem

func (__ractx *_ra9de7804eCtx) _ra9de7804eIfInit5() {
	__ractx.v4 = readFile(__ractx.v0, __ractx.v2, "a.txt")
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eStep7() {
	__ractx.v0.Fatalf("content = %q", __ractx.v4)
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eThen6() {
	__ractx._ra9de7804eStep7()
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eIf3() {
	__ractx._ra9de7804eIfInit5()
	if __ractx._ra9de7804eCond4() {
		__ractx._ra9de7804eThen6()
	}
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eIfInit10() {
	_, __ractx.v5 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eStep12() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v5)
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eThen11() {
	__ractx._ra9de7804eStep12()
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eIf8() {
	__ractx._ra9de7804eIfInit10()
	if __ractx._ra9de7804eCond9() {
		__ractx._ra9de7804eThen11()
	}
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eCond14() bool {
	return __ractx.v6 != "one\ntwo\nthree\n"
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eIfInit15() {
	__ractx.v6 = readFile(__ractx.v0, __ractx.v2, "a.txt")
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eStep17() {
	__ractx.v0.Fatalf("after undo: %q", __ractx.v6)
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eThen16() {
	__ractx._ra9de7804eStep17()
}
func (__ractx *_ra9de7804eCtx) _ra9de7804eIf13() {
	__ractx._ra9de7804eIfInit15()
	if __ractx._ra9de7804eCond14() {
		__ractx._ra9de7804eThen16()
	}
}
func (__ractx *_ra9de7804eCtx) execute() {
	__ractx._ra9de7804eStep1()
	__ractx._ra9de7804eStep2()
	__ractx._ra9de7804eIf3()
	__ractx._ra9de7804eIf8()
	__ractx._ra9de7804eIf13()
}

var _ra9de7804eReturn = &struct{}{}

type _ra9de7804eLoop struct {
	id        int
	breakLoop bool
}

func _ra9de7804eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9de7804eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9de7804eReturn {
		panic(value)
	}
}
func _ra9de7804eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9de7804eRecoverLoop(id, recover())
	}()
	fn()
	return
}
