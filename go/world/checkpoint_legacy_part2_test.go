package world

func (__ractx *_rab1b5af93Ctx) _rab1b5af93Cond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93IfInit19() {
	__ractx.v7 = __ractx.v2.Verify()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step21() {
	__ractx.v0.Fatalf("verify legacy record: %v", __ractx.v7)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Then20() {
	__ractx._rab1b5af93Step21()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93If17() {
	__ractx._rab1b5af93IfInit19()
	if __ractx._rab1b5af93Cond18() {
		__ractx._rab1b5af93Then20()
	}
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93IfInit24() {
	_, __ractx.v8 = __ractx.v2.Append("write b.txt", nil)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step26() {
	__ractx.v0.Fatalf("append after legacy record: %v", __ractx.v8)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Then25() {
	__ractx._rab1b5af93Step26()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93If22() {
	__ractx._rab1b5af93IfInit24()
	if __ractx._rab1b5af93Cond23() {
		__ractx._rab1b5af93Then25()
	}
}
func (__ractx *_rab1b5af93Ctx) execute() {
	__ractx._rab1b5af93Step1()
	__ractx._rab1b5af93If2()
	__ractx._rab1b5af93Step6()
	__ractx._rab1b5af93If7()
	__ractx._rab1b5af93Step11()
	__ractx._rab1b5af93If12()
	__ractx._rab1b5af93Step16()
	__ractx._rab1b5af93If17()
	__ractx._rab1b5af93If22()
}

var _rab1b5af93Return = &struct{}{}

type _rab1b5af93Loop struct {
	id        int
	breakLoop bool
}

func _rab1b5af93RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab1b5af93RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab1b5af93Return {
		panic(value)
	}
}
func _rab1b5af93RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab1b5af93RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab1b5af93RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab1b5af93Loop)
	if !_rab1b5af93LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab1b5af93LoopMatches(signal _rab1b5af93Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
