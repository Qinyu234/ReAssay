package store

func (__ractx *_ra35bcb1daCtx) _ra35bcb1daThen27() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v11
		panic(_ra35bcb1daReturn)
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daIf24() {
	__ractx._ra35bcb1daIfInit26()
	if __ractx._ra35bcb1daCond25() {
		__ractx._ra35bcb1daThen27()
	}
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daLoop23() {
	__ractx._ra35bcb1daIf24()
}
func (__ractx *_ra35bcb1daCtx) _ra35bcb1daRange21() {
	__ractx._ra35bcb1daRangeValue22()
	for _, __ractx.v10 = range __ractx.t13 {
		if _ra35bcb1daRunLoop(2, func() {
			__ractx._ra35bcb1daLoop23()
		}) {
			return
		}
	}
}
func (__ractx *_ra35bcb1daCtx) execute() {
	__ractx._ra35bcb1daIf1()
	__ractx._ra35bcb1daStep4()
	__ractx._ra35bcb1daIf5()
	{
		deferFn := __ractx.v4.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra35bcb1daStep8()
	__ractx._ra35bcb1daFor9()
	__ractx._ra35bcb1daIf17()
	__ractx._ra35bcb1daRange21()
	{
		__ractx.t2, __ractx.t3 = __ractx.v6, nil
		panic(_ra35bcb1daReturn)
	}
}

var _ra35bcb1daReturn = &struct{}{}

type _ra35bcb1daLoop struct {
	id        int
	breakLoop bool
}

func _ra35bcb1daRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra35bcb1daRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra35bcb1daReturn {
		panic(value)
	}
}
func _ra35bcb1daRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra35bcb1daRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra35bcb1daRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra35bcb1daLoop)
	if !_ra35bcb1daLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra35bcb1daLoopMatches(signal _ra35bcb1daLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra35bcb1daAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
