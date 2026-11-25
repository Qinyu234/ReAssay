package hlc

func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen34() {
	__ractx._ra3996bbeeStep35()
	__ractx._ra3996bbeeRange36()
	__ractx._ra3996bbeeStep40()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf32() {
	if __ractx._ra3996bbeeCond33() {
		__ractx._ra3996bbeeThen34()
	}
}
func (__ractx *_ra3996bbeeCtx) execute() {
	__ractx._ra3996bbeeStep1()
	__ractx._ra3996bbeeIf2()
	__ractx._ra3996bbeeStep6()
	__ractx._ra3996bbeeIf7()
	__ractx._ra3996bbeeStep12()
	__ractx._ra3996bbeeIf13()
	__ractx._ra3996bbeeIf17()
	__ractx._ra3996bbeeStep22()
	__ractx._ra3996bbeeIf23()
	__ractx._ra3996bbeeStep27()
	__ractx._ra3996bbeeIf28()
	__ractx._ra3996bbeeIf32()
}

var _ra3996bbeeReturn = &struct{}{}

type _ra3996bbeeLoop struct {
	id        int
	breakLoop bool
}

func _ra3996bbeeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3996bbeeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3996bbeeReturn {
		panic(value)
	}
}
func _ra3996bbeeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3996bbeeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3996bbeeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3996bbeeLoop)
	if !_ra3996bbeeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3996bbeeLoopMatches(signal _ra3996bbeeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3996bbeeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3996bbeeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
