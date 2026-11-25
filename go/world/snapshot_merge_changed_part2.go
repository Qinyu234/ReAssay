package world

import "fmt"

func (__ractx *_ra87d46dcCtx) _ra87d46dcStep19() {
	*__ractx.v3 = append(*__ractx.v3, Pair{Forward: Op{Kind: KindRedirect,
		Path: __ractx.v5, Content: __ractx.v9}, Inverse: Op{Kind: KindRedirect, Path: __ractx.v5, Content: __ractx.v6}})
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcThen18() {
	__ractx._ra87d46dcStep19()
	panic(_ra87d46dcLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcIf16() {
	if __ractx._ra87d46dcCond17() {
		__ractx._ra87d46dcThen18()
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcStep20() {
	__ractx.v13 = Op{Kind: KindSplice, Path: __ractx.v5, Off: __ractx.v10, Drop: __ractx.v11, Content: __ractx.v12}
	__ractx.v14, __ractx.v8 = __ractx.v13.inverseSplice(__ractx.v6)
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcCond22() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcThen23() {
	{
		__ractx.t4 = fmt.Errorf("external program changed %s but no locatable inverse can be "+
			"computed; refusing to record: %w", __ractx.v5, __ractx.v8)
		panic(_ra87d46dcReturn)
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcIf21() {
	if __ractx._ra87d46dcCond22() {
		__ractx._ra87d46dcThen23()
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcStep24() {
	*__ractx.v3 = append(*__ractx.v3, Pair{Forward: __ractx.v13, Inverse: __ractx.v14})
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcLoop3() {
	__ractx._ra87d46dcStep4()
	__ractx._ra87d46dcIf5()
	__ractx._ra87d46dcIf8()
	__ractx._ra87d46dcStep11()
	__ractx._ra87d46dcIf12()
	__ractx._ra87d46dcStep15()
	__ractx._ra87d46dcIf16()
	__ractx._ra87d46dcStep20()
	__ractx._ra87d46dcIf21()
	__ractx._ra87d46dcStep24()
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcRange1() {
	__ractx._ra87d46dcRangeValue2()
	for _, __ractx.v5 = range __ractx.t16 {
		if _ra87d46dcRunLoop(1, func() {
			__ractx._ra87d46dcLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra87d46dcCtx) execute() {
	__ractx._ra87d46dcRange1()
	{
		__ractx.t4 = nil
		panic(_ra87d46dcReturn)
	}
}

var _ra87d46dcReturn = &struct{}{}

type _ra87d46dcLoop struct {
	id        int
	breakLoop bool
}

func _ra87d46dcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra87d46dcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra87d46dcReturn {
		panic(value)
	}
}
func _ra87d46dcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra87d46dcRecoverLoop(id, recover())
	}()
	fn()
	return
}
