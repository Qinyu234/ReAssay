package llm

func (__ractx *_ra2fd3e2dcCtx) execute() {
	__ractx._ra2fd3e2dcStep1()
	{
		__ractx.v4 = *new(string)
	}
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._ra2fd3e2dcStep2()
	__ractx._ra2fd3e2dcFor3()
	__ractx._ra2fd3e2dcIf29()
	{
		__ractx.t2 = __ractx.v6()
		panic(_ra2fd3e2dcReturn)
	}
}

var _ra2fd3e2dcReturn = &struct{}{}

type _ra2fd3e2dcLoop struct {
	id        int
	breakLoop bool
}

func _ra2fd3e2dcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2fd3e2dcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2fd3e2dcReturn {
		panic(value)
	}
}
func _ra2fd3e2dcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2fd3e2dcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2fd3e2dcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2fd3e2dcLoop)
	if !_ra2fd3e2dcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2fd3e2dcLoopMatches(signal _ra2fd3e2dcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2fd3e2dcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2fd3e2dcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
