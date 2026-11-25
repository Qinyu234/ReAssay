package commentlint

func _ra1ab69217RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1ab69217Return {
		panic(value)
	}
}
func _ra1ab69217RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1ab69217RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1ab69217RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1ab69217Loop)
	if !_ra1ab69217LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1ab69217LoopMatches(signal _ra1ab69217Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1ab69217All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1ab69217Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func findPowerShellQuoteEnd(text string, from int, quote byte) (result1 int, result2 bool) {
	__ractx := &_ra85159821Ctx{v0: text, v1: from, v2: quote}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra85159821RecoverReturn(value)
	}()
	defer func() {
		_ra85159821RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra85159821Ctx struct {
	v0     string
	v1     int
	v2     byte
	t3     int
	t4     bool
	v5     int
	defers []func()
}

func (__ractx *_ra85159821Ctx) _ra85159821Step1() {
	__ractx.v5 = __ractx.v1
}
func (__ractx *_ra85159821Ctx) _ra85159821Cond3() bool {
	return __ractx.v5 < len(__ractx.v0)
}
func (__ractx *_ra85159821Ctx) _ra85159821Cond6() bool {
	return __ractx.v2 == '"'
}
func (__ractx *_ra85159821Ctx) _ra85159821Cond9() bool {
	return __ractx.v0[__ractx.v5] == '`'
}
func (__ractx *_ra85159821Ctx) _ra85159821Step11() {
	__ractx.v5 += 2
}
func (__ractx *_ra85159821Ctx) _ra85159821Then10() {
	__ractx._ra85159821Step11()
	panic(_ra85159821Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra85159821Ctx) _ra85159821If8() {
	if __ractx._ra85159821Cond9() {
		__ractx._ra85159821Then10()
	}
}
