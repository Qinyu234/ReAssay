package llm

import "time"

func (__ractx *_raf7484d4bCtx) _raf7484d4bCond2() bool {
	return __ractx.v1 == ""
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bThen3() {
	{
		panic(_raf7484d4bReturn)
	}
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bIf1() {
	if __ractx._raf7484d4bCond2() {
		__ractx._raf7484d4bThen3()
	}
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bCond5() bool {
	return __ractx.v0.ttft == 0
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bStep7() {
	__ractx.v0.ttft = time.Since(__ractx.v0.start)
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bThen6() {
	__ractx._raf7484d4bStep7()
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bIf4() {
	if __ractx._raf7484d4bCond5() {
		__ractx._raf7484d4bThen6()
	}
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bStep8() {
	__ractx.v0.text.WriteString(__ractx.v1)
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bCond10() bool {
	return __ractx.v0.onDelta != nil
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bStep12() {
	__ractx.v0.onDelta(__ractx.v1)
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bThen11() {
	__ractx._raf7484d4bStep12()
}
func (__ractx *_raf7484d4bCtx) _raf7484d4bIf9() {
	if __ractx._raf7484d4bCond10() {
		__ractx._raf7484d4bThen11()
	}
}
func (__ractx *_raf7484d4bCtx) execute() {
	__ractx._raf7484d4bIf1()
	__ractx._raf7484d4bIf4()
	__ractx._raf7484d4bStep8()
	__ractx._raf7484d4bIf9()
}

var _raf7484d4bReturn = &struct{}{}

type _raf7484d4bLoop struct {
	id        int
	breakLoop bool
}

func _raf7484d4bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf7484d4bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf7484d4bReturn {
		panic(value)
	}
}
func _raf7484d4bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf7484d4bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf7484d4bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf7484d4bLoop)
	if !_raf7484d4bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
