package modelserver

func (__ractx *_ra8dfaf21eCtx) execute() {
	{
		__ractx.t1 = __ractx.v0 >= '0' && __ractx.v0 <= '9' || __ractx.v0 >= 'a' && __ractx.v0 <= 'f'
		panic(_ra8dfaf21eReturn)
	}
}

var _ra8dfaf21eReturn = &struct{}{}

type _ra8dfaf21eLoop struct {
	id        int
	breakLoop bool
}

func _ra8dfaf21eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8dfaf21eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8dfaf21eReturn {
		panic(value)
	}
}
func _ra8dfaf21eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8dfaf21eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8dfaf21eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8dfaf21eLoop)
	if !_ra8dfaf21eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8dfaf21eLoopMatches(signal _ra8dfaf21eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8dfaf21eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8dfaf21eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
