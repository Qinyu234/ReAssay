package world

func (__ractx *_rab7f20808Ctx) _rab7f20808Then17() {
	{
		__ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = uint64(__ractx.v6-1),
			__ractx.v3+1, __ractx.v0[__ractx.v6-1:__ractx.v6], true
		panic(_rab7f20808Return)
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808If15() {
	if __ractx._rab7f20808Cond16() {
		__ractx._rab7f20808Then17()
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Cond19() bool {
	return len(__ractx.v0) > int(__ractx.v3)
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Then20() {
	{
		__ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = 0, __ractx.v3+1, __ractx.v1[:1], true
		panic(_rab7f20808Return)
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808If18() {
	if __ractx._rab7f20808Cond19() {
		__ractx._rab7f20808Then20()
	}
}
func (__ractx *_rab7f20808Ctx) execute() {
	__ractx._rab7f20808Step1()
	__ractx._rab7f20808For2()
	__ractx._rab7f20808Step6()
	__ractx._rab7f20808For7()
	__ractx._rab7f20808Step11()
	__ractx._rab7f20808If12()
	__ractx._rab7f20808If15()
	__ractx._rab7f20808If18()
	{
		__ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = 0, 0, nil, false
		panic(_rab7f20808Return)
	}
}

var _rab7f20808Return = &struct{}{}

type _rab7f20808Loop struct {
	id        int
	breakLoop bool
}

func _rab7f20808RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab7f20808RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab7f20808Return {
		panic(value)
	}
}
func _rab7f20808RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab7f20808RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab7f20808RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab7f20808Loop)
	if !_rab7f20808LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab7f20808LoopMatches(signal _rab7f20808Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab7f20808All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab7f20808Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
