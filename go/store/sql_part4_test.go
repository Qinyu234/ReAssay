package store

func (__ractx *_rac03fe994Ctx) _rac03fe994Then28() {
	__ractx._rac03fe994Step29()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994If26() {
	if __ractx._rac03fe994Cond27() {
		__ractx._rac03fe994Then28()
	}
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Cond31() bool {
	return __ractx.v6.ID() != __ractx.v2.ID() || len(__ractx.v6.History()) != 1
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Step33() {
	__ractx.v0.Fatalf("switching back should reconnect to the 1 record of history f"+
		"or %s, got %s / %d records", __ractx.v2.ID(), __ractx.v6.ID(), len(__ractx.v6.History()))
}
func (__ractx *_rac03fe994Ctx) _rac03fe994Then32() {
	__ractx._rac03fe994Step33()
}
func (__ractx *_rac03fe994Ctx) _rac03fe994If30() {
	if __ractx._rac03fe994Cond31() {
		__ractx._rac03fe994Then32()
	}
}
func (__ractx *_rac03fe994Ctx) execute() {
	__ractx._rac03fe994Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rac03fe994Step2()
	__ractx._rac03fe994If3()
	__ractx._rac03fe994If7()
	__ractx._rac03fe994Step12()
	__ractx._rac03fe994If13()
	__ractx._rac03fe994If17()
	__ractx._rac03fe994If21()
	__ractx._rac03fe994Step25()
	__ractx._rac03fe994If26()
	__ractx._rac03fe994If30()
}

var _rac03fe994Return = &struct{}{}

type _rac03fe994Loop struct {
	id        int
	breakLoop bool
}

func _rac03fe994RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac03fe994RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac03fe994Return {
		panic(value)
	}
}
func _rac03fe994RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac03fe994RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac03fe994RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac03fe994Loop)
	if !_rac03fe994LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac03fe994LoopMatches(signal _rac03fe994Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac03fe994All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
