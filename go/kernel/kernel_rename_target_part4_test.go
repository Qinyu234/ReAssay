package kernel

func (__ractx *_raacda79eaCtx) _raacda79eaStep21() {
	__ractx.v0.Fatalf("source content after failure = %q", __ractx.v5)
}
func (__ractx *_raacda79eaCtx) _raacda79eaThen20() {
	__ractx._raacda79eaStep21()
}
func (__ractx *_raacda79eaCtx) _raacda79eaIf17() {
	__ractx._raacda79eaIfInit19()
	if __ractx._raacda79eaCond18() {
		__ractx._raacda79eaThen20()
	}
}
func (__ractx *_raacda79eaCtx) execute() {
	__ractx._raacda79eaStep1()
	__ractx._raacda79eaIf2()
	__ractx._raacda79eaIf7()
	__ractx._raacda79eaIf12()
	__ractx._raacda79eaIf17()
}

var _raacda79eaReturn = &struct{}{}

type _raacda79eaLoop struct {
	id        int
	breakLoop bool
}

func _raacda79eaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raacda79eaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raacda79eaReturn {
		panic(value)
	}
}
func _raacda79eaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raacda79eaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raacda79eaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raacda79eaLoop)
	if !_raacda79eaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raacda79eaLoopMatches(signal _raacda79eaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raacda79eaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raacda79eaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
