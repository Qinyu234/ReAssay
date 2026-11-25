package world

func (__ractx *_ra660d085Ctx) _ra660d085Then58() {
	__ractx._ra660d085Step59()
}
func (__ractx *_ra660d085Ctx) _ra660d085If55() {
	__ractx._ra660d085IfInit57()
	if __ractx._ra660d085Cond56() {
		__ractx._ra660d085Then58()
	}
}
func (__ractx *_ra660d085Ctx) execute() {
	__ractx._ra660d085Step1()
	__ractx._ra660d085If2()
	__ractx._ra660d085Step6()
	__ractx._ra660d085For7()
	__ractx._ra660d085Step17()
	__ractx._ra660d085If18()
	__ractx._ra660d085If22()
	__ractx._ra660d085If27()
	__ractx._ra660d085Step32()
	__ractx._ra660d085If33()
	__ractx._ra660d085If37()
	__ractx._ra660d085Step41()
	__ractx._ra660d085If42()
	__ractx._ra660d085If46()
	__ractx._ra660d085If50()
	__ractx._ra660d085If55()
}

var _ra660d085Return = &struct{}{}

type _ra660d085Loop struct {
	id        int
	breakLoop bool
}

func _ra660d085RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra660d085RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra660d085Return {
		panic(value)
	}
}
func _ra660d085RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra660d085RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra660d085RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra660d085Loop)
	if !_ra660d085LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra660d085LoopMatches(signal _ra660d085Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra660d085All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra660d085Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
