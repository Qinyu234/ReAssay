package world

import "fmt"

func (__ractx *_ra3b3c780bCtx) _ra3b3c780bCond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bThen18() {
	{
		__ractx.t1 = fmt.Errorf("chain line %d (seq %d): %w", __ractx.v5, __ractx.v4.Seq, __ractx.v8)
		panic(_ra3b3c780bReturn)
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bIf16() {
	if __ractx._ra3b3c780bCond17() {
		__ractx._ra3b3c780bThen18()
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bCond20() bool {
	return __ractx.v7 != __ractx.v4.Hash
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bThen21() {
	{
		__ractx.t1 = fmt.Errorf("chain line %d (seq %d): hash = %s, recomputed %s",
			__ractx.v5, __ractx.v4.Seq, __ractx.v4.Hash, __ractx.v7)
		panic(_ra3b3c780bReturn)
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bIf19() {
	if __ractx._ra3b3c780bCond20() {
		__ractx._ra3b3c780bThen21()
	}
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bStep22() {
	__ractx.v2 = __ractx.v4.Hash
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bLoop4() {
	__ractx._ra3b3c780bStep5()
	__ractx._ra3b3c780bIf6()
	__ractx._ra3b3c780bIf9()
	__ractx._ra3b3c780bIf12()
	__ractx._ra3b3c780bStep15()
	__ractx._ra3b3c780bIf16()
	__ractx._ra3b3c780bIf19()
	__ractx._ra3b3c780bStep22()
}
func (__ractx *_ra3b3c780bCtx) _ra3b3c780bRange2() {
	__ractx._ra3b3c780bRangeValue3()
	for __ractx.v3, __ractx.v4 = range __ractx.t10 {
		if _ra3b3c780bRunLoop(1, func() {
			__ractx._ra3b3c780bLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra3b3c780bCtx) execute() {
	__ractx._ra3b3c780bStep1()
	__ractx._ra3b3c780bRange2()
	{
		__ractx.t1 = nil
		panic(_ra3b3c780bReturn)
	}
}

var _ra3b3c780bReturn = &struct{}{}

type _ra3b3c780bLoop struct {
	id        int
	breakLoop bool
}

func _ra3b3c780bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3b3c780bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3b3c780bReturn {
		panic(value)
	}
}
func _ra3b3c780bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3b3c780bRecoverLoop(id, recover())
	}()
	fn()
	return
}
