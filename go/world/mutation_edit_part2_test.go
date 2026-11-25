package world

func (__ractx *_ra94830dbcCtx) _ra94830dbcStep13() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Read("a.txt")
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcCond15() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcStep17() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcThen16() {
	__ractx._ra94830dbcStep17()
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcIf14() {
	if __ractx._ra94830dbcCond15() {
		__ractx._ra94830dbcThen16()
	}
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcCond19() bool {
	return __ractx.v5 != "only\n"
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcStep21() {
	__ractx.v0.Fatalf("a failed sed_subst modified the file: %q", __ractx.v5)
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcThen20() {
	__ractx._ra94830dbcStep21()
}
func (__ractx *_ra94830dbcCtx) _ra94830dbcIf18() {
	if __ractx._ra94830dbcCond19() {
		__ractx._ra94830dbcThen20()
	}
}
func (__ractx *_ra94830dbcCtx) execute() {
	__ractx._ra94830dbcStep1()
	__ractx._ra94830dbcIf2()
	__ractx._ra94830dbcStep7()
	__ractx._ra94830dbcIf8()
	__ractx._ra94830dbcStep13()
	__ractx._ra94830dbcIf14()
	__ractx._ra94830dbcIf18()
}

var _ra94830dbcReturn = &struct{}{}

type _ra94830dbcLoop struct {
	id        int
	breakLoop bool
}

func _ra94830dbcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra94830dbcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra94830dbcReturn {
		panic(value)
	}
}
func _ra94830dbcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra94830dbcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra94830dbcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra94830dbcLoop)
	if !_ra94830dbcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra94830dbcLoopMatches(signal _ra94830dbcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra94830dbcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
