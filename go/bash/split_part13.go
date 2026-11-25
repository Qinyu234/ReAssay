package bash

import "strings"

func (__ractx *_ra4317608bCtx) execute() {
	{
		__ractx.v3 = *new([]Token)
	}
	{
		__ractx.v4 = *new(strings.Builder)
	}
	__ractx._ra4317608bStep1()
	__ractx._ra4317608bStep2()
	__ractx._ra4317608bStep3()
	__ractx._ra4317608bStep4()
	__ractx._ra4317608bStep5()
	__ractx._ra4317608bStep6()
	__ractx._ra4317608bStep7()
	__ractx._ra4317608bStep8()
	__ractx._ra4317608bFor9()
	__ractx._ra4317608bStep157()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra4317608bReturn)
	}
}

var _ra4317608bReturn = &struct{}{}

type _ra4317608bLoop struct {
	id        int
	breakLoop bool
}

func _ra4317608bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4317608bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4317608bReturn {
		panic(value)
	}
}
func _ra4317608bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4317608bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4317608bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4317608bLoop)
	if !_ra4317608bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4317608bLoopMatches(signal _ra4317608bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4317608bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4317608bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func boundary(ch rune) bool {
	return strings.ContainsRune(" \t;|&(){}!", ch)
}
func isExpansionStart(ch rune) (result1 bool) {
	__ractx := &_raf4b76c84Ctx{v0: ch}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf4b76c84RecoverReturn(value)
	}()
	defer func() {
		_raf4b76c84RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf4b76c84Ctx struct {
	v0     rune
	t1     bool
	defers []func()
}
