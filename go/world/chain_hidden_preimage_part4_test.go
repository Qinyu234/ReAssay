package world

func (__ractx *_ra4edad71eCtx) execute() {
	__ractx._ra4edad71eStep1()
	__ractx._ra4edad71eIf2()
	__ractx._ra4edad71eIf6()
	__ractx._ra4edad71eStep11()
	__ractx._ra4edad71eIf12()
	__ractx._ra4edad71eIf16()
	__ractx._ra4edad71eIf20()
	__ractx._ra4edad71eStep25()
	__ractx._ra4edad71eIf26()
	__ractx._ra4edad71eIf31()
	__ractx._ra4edad71eIf41()
	__ractx._ra4edad71eStep46()
	__ractx._ra4edad71eIf47()
	__ractx._ra4edad71eIf51()
	__ractx._ra4edad71eIf55()
}

var _ra4edad71eReturn = &struct{}{}

type _ra4edad71eLoop struct {
	id        int
	breakLoop bool
}

func _ra4edad71eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4edad71eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4edad71eReturn {
		panic(value)
	}
}
func _ra4edad71eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4edad71eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4edad71eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4edad71eLoop)
	if !_ra4edad71eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4edad71eLoopMatches(signal _ra4edad71eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4edad71eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4edad71eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
