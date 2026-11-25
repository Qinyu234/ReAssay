package perm

func (__ractx *_rac148807eCtx) _rac148807eCond28() bool {
	return __ractx.v7 == nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit29() {
	__ractx.v7 = __ractx.v1.AllowsWrite("notes.txt")
}
func (__ractx *_rac148807eCtx) _rac148807eStep31() {
	__ractx.v0.Fatal("a read-only capability should not allow writes")
}
func (__ractx *_rac148807eCtx) _rac148807eThen30() {
	__ractx._rac148807eStep31()
}
func (__ractx *_rac148807eCtx) _rac148807eIf27() {
	__ractx._rac148807eIfInit29()
	if __ractx._rac148807eCond28() {
		__ractx._rac148807eThen30()
	}
}
func (__ractx *_rac148807eCtx) _rac148807eCond33() bool {
	return __ractx.v8 == nil
}
func (__ractx *_rac148807eCtx) _rac148807eIfInit34() {
	__ractx.v8 = __ractx.v1.AllowsExec("sh")
}
func (__ractx *_rac148807eCtx) _rac148807eStep36() {
	__ractx.v0.Fatal("a read-only capability should not allow execution")
}
func (__ractx *_rac148807eCtx) _rac148807eThen35() {
	__ractx._rac148807eStep36()
}
func (__ractx *_rac148807eCtx) _rac148807eIf32() {
	__ractx._rac148807eIfInit34()
	if __ractx._rac148807eCond33() {
		__ractx._rac148807eThen35()
	}
}
func (__ractx *_rac148807eCtx) execute() {
	__ractx._rac148807eStep1()
	__ractx._rac148807eIf2()
	__ractx._rac148807eIf7()
	__ractx._rac148807eIf12()
	__ractx._rac148807eIf17()
	__ractx._rac148807eIf22()
	__ractx._rac148807eIf27()
	__ractx._rac148807eIf32()
}

var _rac148807eReturn = &struct{}{}

type _rac148807eLoop struct {
	id        int
	breakLoop bool
}

func _rac148807eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac148807eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac148807eReturn {
		panic(value)
	}
}
func _rac148807eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac148807eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac148807eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac148807eLoop)
	if !_rac148807eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac148807eLoopMatches(signal _rac148807eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
