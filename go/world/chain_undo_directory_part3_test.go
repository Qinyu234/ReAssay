package world

func (__ractx *_ra3b36174eCtx) _ra3b36174eIf37() {
	if __ractx._ra3b36174eCond38() {
		__ractx._ra3b36174eThen39()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eElse36() {
	__ractx._ra3b36174eIf37()
}
func (__ractx *_ra3b36174eCtx) execute() {
	__ractx._ra3b36174eStep1()
	__ractx._ra3b36174eIf2()
	__ractx._ra3b36174eStep6()
	__ractx._ra3b36174eIf7()
	__ractx._ra3b36174eIf11()
	__ractx._ra3b36174eStep16()
	__ractx._ra3b36174eIf17()
	__ractx._ra3b36174eIf21()
	__ractx._ra3b36174eIf26()
	__ractx._ra3b36174eIf31()
}

var _ra3b36174eReturn = &struct{}{}

type _ra3b36174eLoop struct {
	id        int
	breakLoop bool
}

func _ra3b36174eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3b36174eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3b36174eReturn {
		panic(value)
	}
}
func _ra3b36174eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3b36174eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3b36174eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3b36174eLoop)
	if !_ra3b36174eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3b36174eLoopMatches(signal _ra3b36174eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3b36174eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3b36174eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
