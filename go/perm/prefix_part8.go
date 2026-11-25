package perm

func (__ractx *_ra38d532c8Ctx) execute() {
	__ractx._ra38d532c8If1()
	__ractx._ra38d532c8If4()
	__ractx._ra38d532c8Step7()
	__ractx._ra38d532c8Step8()
	__ractx._ra38d532c8If9()
	__ractx._ra38d532c8Range12()
	{
		__ractx.t2 = nil
		panic(_ra38d532c8Return)
	}
}

var _ra38d532c8Return = &struct{}{}

type _ra38d532c8Loop struct {
	id        int
	breakLoop bool
}

func _ra38d532c8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra38d532c8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra38d532c8Return {
		panic(value)
	}
}
func _ra38d532c8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra38d532c8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra38d532c8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra38d532c8Loop)
	if !_ra38d532c8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra38d532c8LoopMatches(signal _ra38d532c8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra38d532c8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra38d532c8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
