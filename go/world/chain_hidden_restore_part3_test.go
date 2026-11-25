package world

func (__ractx *_ra66d80155Ctx) execute() {
	__ractx._ra66d80155Step1()
	__ractx._ra66d80155If2()
	__ractx._ra66d80155If6()
	__ractx._ra66d80155Step11()
	__ractx._ra66d80155If12()
	__ractx._ra66d80155If16()
	__ractx._ra66d80155If21()
	__ractx._ra66d80155Step26()
	__ractx._ra66d80155If27()
	__ractx._ra66d80155If31()
	__ractx._ra66d80155If35()
}

var _ra66d80155Return = &struct{}{}

type _ra66d80155Loop struct {
	id        int
	breakLoop bool
}

func _ra66d80155RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra66d80155RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra66d80155Return {
		panic(value)
	}
}
func _ra66d80155RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra66d80155RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra66d80155RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra66d80155Loop)
	if !_ra66d80155LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra66d80155LoopMatches(signal _ra66d80155Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra66d80155All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra66d80155Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
