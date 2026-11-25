package world

func (__ractx *_rab7ca21feCtx) execute() {
	__ractx._rab7ca21feStep1()
	__ractx._rab7ca21feStep2()
	__ractx._rab7ca21feStep3()
	{
		__ractx.v6 = *new(ErrNoBlob)
	}
	__ractx._rab7ca21feIf4()
	__ractx._rab7ca21feIf8()
}

var _rab7ca21feReturn = &struct{}{}

type _rab7ca21feLoop struct {
	id        int
	breakLoop bool
}

func _rab7ca21feRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab7ca21feRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab7ca21feReturn {
		panic(value)
	}
}
func _rab7ca21feRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab7ca21feRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab7ca21feRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab7ca21feLoop)
	if !_rab7ca21feLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab7ca21feLoopMatches(signal _rab7ca21feLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab7ca21feAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab7ca21feAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
