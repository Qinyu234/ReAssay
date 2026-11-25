package world

func (__ractx *_ra76a8153Ctx) _ra76a8153IfInit41() {
	_, __ractx.v10, __ractx.v11 = __ractx.v3.Interrupted()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step43() {
	__ractx.v0.Fatalf("marker cleared but still present: ok=%v err=%v", __ractx.v10, __ractx.v11)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then42() {
	__ractx._ra76a8153Step43()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If39() {
	__ractx._ra76a8153IfInit41()
	if __ractx._ra76a8153Cond40() {
		__ractx._ra76a8153Then42()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond45() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra76a8153Ctx) _ra76a8153IfInit46() {
	__ractx.v12 = __ractx.v3.End()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step48() {
	__ractx.v0.Fatalf("clearing the marker twice returned an error: %v", __ractx.v12)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then47() {
	__ractx._ra76a8153Step48()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If44() {
	__ractx._ra76a8153IfInit46()
	if __ractx._ra76a8153Cond45() {
		__ractx._ra76a8153Then47()
	}
}
func (__ractx *_ra76a8153Ctx) execute() {
	__ractx._ra76a8153Step1()
	__ractx._ra76a8153If2()
	__ractx._ra76a8153Step6()
	__ractx._ra76a8153If7()
	__ractx._ra76a8153If11()
	__ractx._ra76a8153If16()
	__ractx._ra76a8153Step21()
	__ractx._ra76a8153If22()
	__ractx._ra76a8153If26()
	__ractx._ra76a8153If30()
	__ractx._ra76a8153If34()
	__ractx._ra76a8153If39()
	__ractx._ra76a8153If44()
}

var _ra76a8153Return = &struct{}{}

type _ra76a8153Loop struct {
	id        int
	breakLoop bool
}

func _ra76a8153RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra76a8153RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra76a8153Return {
		panic(value)
	}
}
func _ra76a8153RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra76a8153RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra76a8153RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra76a8153Loop)
	if !_ra76a8153LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra76a8153LoopMatches(signal _ra76a8153Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
