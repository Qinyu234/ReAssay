package world

func (__ractx *_ra903a9cbeCtx) _ra903a9cbeThen3() {
	{
		__ractx.t3 = errRangeBounds
		panic(_ra903a9cbeReturn)
	}
}
func (__ractx *_ra903a9cbeCtx) _ra903a9cbeIf1() {
	if __ractx._ra903a9cbeCond2() {
		__ractx._ra903a9cbeThen3()
	}
}
func (__ractx *_ra903a9cbeCtx) execute() {
	__ractx._ra903a9cbeIf1()
	{
		__ractx.t3 = nil
		panic(_ra903a9cbeReturn)
	}
}

var _ra903a9cbeReturn = &struct{}{}

type _ra903a9cbeLoop struct {
	id        int
	breakLoop bool
}

func _ra903a9cbeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra903a9cbeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra903a9cbeReturn {
		panic(value)
	}
}
func _ra903a9cbeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra903a9cbeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra903a9cbeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra903a9cbeLoop)
	if !_ra903a9cbeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra903a9cbeLoopMatches(signal _ra903a9cbeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra903a9cbeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra903a9cbeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
