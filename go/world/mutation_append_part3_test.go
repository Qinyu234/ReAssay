package world

func (__ractx *_ra88d796a8Ctx) execute() {
	__ractx._ra88d796a8Step1()
	__ractx._ra88d796a8If2()
	__ractx._ra88d796a8Step7()
	__ractx._ra88d796a8If8()
	__ractx._ra88d796a8If12()
	__ractx._ra88d796a8Step17()
	__ractx._ra88d796a8If18()
	__ractx._ra88d796a8If22()
	__ractx._ra88d796a8If26()
	__ractx._ra88d796a8Step31()
	__ractx._ra88d796a8If32()
	__ractx._ra88d796a8If36()
}

var _ra88d796a8Return = &struct{}{}

type _ra88d796a8Loop struct {
	id        int
	breakLoop bool
}

func _ra88d796a8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra88d796a8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra88d796a8Return {
		panic(value)
	}
}
func _ra88d796a8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra88d796a8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra88d796a8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra88d796a8Loop)
	if !_ra88d796a8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra88d796a8LoopMatches(signal _ra88d796a8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra88d796a8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra88d796a8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
