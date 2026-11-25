package scheduler

import "sync"

func (__ractx *_rab2d4e883Ctx) _rab2d4e883Then15() {
	__ractx._rab2d4e883Step16()
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883If13() {
	if __ractx._rab2d4e883Cond14() {
		__ractx._rab2d4e883Then15()
	}
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Cond18() bool {
	return __ractx.v6[1].Index != 1 || __ractx.v6[1].Value != "fast-value"
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Step20() {
	__ractx.v0.Fatalf("outcome 1 = %+v, want fast-value at index 1", __ractx.v6[1])
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883Then19() {
	__ractx._rab2d4e883Step20()
}
func (__ractx *_rab2d4e883Ctx) _rab2d4e883If17() {
	if __ractx._rab2d4e883Cond18() {
		__ractx._rab2d4e883Then19()
	}
}
func (__ractx *_rab2d4e883Ctx) execute() {
	__ractx._rab2d4e883Step1()
	{
		__ractx.v2 = *new(sync.Mutex)
	}
	__ractx._rab2d4e883Step2()
	__ractx._rab2d4e883Step3()
	{
		deferFn := __ractx.v5
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rab2d4e883Step4()
	__ractx._rab2d4e883If5()
	__ractx._rab2d4e883If9()
	__ractx._rab2d4e883If13()
	__ractx._rab2d4e883If17()
}

var _rab2d4e883Return = &struct{}{}

type _rab2d4e883Loop struct {
	id        int
	breakLoop bool
}

func _rab2d4e883RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab2d4e883RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab2d4e883Return {
		panic(value)
	}
}
func _rab2d4e883RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab2d4e883RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab2d4e883RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab2d4e883Loop)
	if !_rab2d4e883LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab2d4e883LoopMatches(signal _rab2d4e883Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab2d4e883All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
