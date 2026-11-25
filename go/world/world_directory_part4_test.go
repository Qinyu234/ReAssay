package world

func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit29() {
	__ractx.v8 = __ractx.v1.Rename("src", "a/dst")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step31() {
	__ractx.v0.Fatalf("Rename failed when the parent directory exists: %v", __ractx.v8)
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then30() {
	__ractx._raf45a6894Step31()
}
func (__ractx *_raf45a6894Ctx) _raf45a6894If27() {
	__ractx._raf45a6894IfInit29()
	if __ractx._raf45a6894Cond28() {
		__ractx._raf45a6894Then30()
	}
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Cond33() bool {
	return __ractx.v10 != nil || __ractx.v9 != "x"
}
func (__ractx *_raf45a6894Ctx) _raf45a6894IfInit34() {
	__ractx.v9, __ractx.v10 = __ractx.v1.Read("a/dst")
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Step36() {
	__ractx.v0.Fatalf("a/dst = %q, %v", __ractx.v9, __ractx.v10)
}
func (__ractx *_raf45a6894Ctx) _raf45a6894Then35() {
	__ractx._raf45a6894Step36()
}
func (__ractx *_raf45a6894Ctx) _raf45a6894If32() {
	__ractx._raf45a6894IfInit34()
	if __ractx._raf45a6894Cond33() {
		__ractx._raf45a6894Then35()
	}
}
func (__ractx *_raf45a6894Ctx) execute() {
	__ractx._raf45a6894Step1()
	__ractx._raf45a6894If2()
	__ractx._raf45a6894If7()
	__ractx._raf45a6894If12()
	__ractx._raf45a6894If17()
	__ractx._raf45a6894If22()
	__ractx._raf45a6894If27()
	__ractx._raf45a6894If32()
}

var _raf45a6894Return = &struct{}{}

type _raf45a6894Loop struct {
	id        int
	breakLoop bool
}

func _raf45a6894RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf45a6894RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf45a6894Return {
		panic(value)
	}
}
func _raf45a6894RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf45a6894RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf45a6894RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf45a6894Loop)
	if !_raf45a6894LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf45a6894LoopMatches(signal _raf45a6894Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf45a6894All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
