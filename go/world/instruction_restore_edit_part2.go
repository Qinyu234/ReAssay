package world

func (__ractx *_ra36ea833fCtx) _ra36ea833fThen16() {
	{
		__ractx.t5, __ractx.t6 = Op{}, __ractx.v8
		panic(_ra36ea833fReturn)
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fIf14() {
	if __ractx._ra36ea833fCond15() {
		__ractx._ra36ea833fThen16()
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fStep17() {
	__ractx.v12, __ractx.v8 = TextLines(__ractx.v4)
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fCond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fThen20() {
	{
		__ractx.t5, __ractx.t6 = Op{}, __ractx.v8
		panic(_ra36ea833fReturn)
	}
}
func (__ractx *_ra36ea833fCtx) _ra36ea833fIf18() {
	if __ractx._ra36ea833fCond19() {
		__ractx._ra36ea833fThen20()
	}
}
func (__ractx *_ra36ea833fCtx) execute() {
	__ractx._ra36ea833fStep1()
	__ractx._ra36ea833fIf2()
	__ractx._ra36ea833fStep5()
	__ractx._ra36ea833fIf6()
	__ractx._ra36ea833fStep9()
	__ractx._ra36ea833fIf10()
	__ractx._ra36ea833fStep13()
	__ractx._ra36ea833fIf14()
	__ractx._ra36ea833fStep17()
	__ractx._ra36ea833fIf18()
	{
		__ractx.t5, __ractx.t6 = Op{Kind: KindSedRestore,
			Path: __ractx.v1, Pre: EncodeBlock(__ractx.v11), Post: EncodeBlock(__ractx.v12), Hint: __ractx.v2}, nil
		panic(_ra36ea833fReturn)
	}
}

var _ra36ea833fReturn = &struct{}{}

type _ra36ea833fLoop struct {
	id        int
	breakLoop bool
}

func _ra36ea833fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra36ea833fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra36ea833fReturn {
		panic(value)
	}
}
func _ra36ea833fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra36ea833fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra36ea833fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra36ea833fLoop)
	if !_ra36ea833fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra36ea833fLoopMatches(signal _ra36ea833fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
