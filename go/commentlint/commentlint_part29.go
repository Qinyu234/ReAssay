package commentlint

func _ra44c48ee2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra44c48ee2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra44c48ee2Return {
		panic(value)
	}
}
func _ra44c48ee2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra44c48ee2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra44c48ee2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra44c48ee2Loop)
	if !_ra44c48ee2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra44c48ee2LoopMatches(signal _ra44c48ee2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra44c48ee2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra44c48ee2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func skipVerbatim(data []byte, start int) (result1 int) {
	__ractx := &_rafd07cae2Ctx{v0: data, v1: start}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rafd07cae2RecoverReturn(value)
	}()
	defer func() {
		_rafd07cae2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafd07cae2Ctx struct {
	v0     []byte
	v1     int
	t2     int
	v3     int
	defers []func()
}

func (__ractx *_rafd07cae2Ctx) _rafd07cae2Step1() {
	__ractx.v3 = __ractx.v1 + 1
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Cond3() bool {
	return __ractx.v3 < len(__ractx.v0)
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Cond6() bool {
	return __ractx.v0[__ractx.v3] == '"'
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Cond9() bool {
	return __ractx.v3+1 < len(__ractx.v0) && __ractx.v0[__ractx.v3+1] == '"'
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Step11() {
	__ractx.v3 += 2
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2Then10() {
	__ractx._rafd07cae2Step11()
	panic(_rafd07cae2Loop{id: 1, breakLoop: false})
}
func (__ractx *_rafd07cae2Ctx) _rafd07cae2If8() {
	if __ractx._rafd07cae2Cond9() {
		__ractx._rafd07cae2Then10()
	}
}
