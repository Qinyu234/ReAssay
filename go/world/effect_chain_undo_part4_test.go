package world

func (__ractx *_ra2079c68Ctx) execute() {
	__ractx._ra2079c68Step1()
	__ractx._ra2079c68If2()
	__ractx._ra2079c68Step6()
	__ractx._ra2079c68If7()
	__ractx._ra2079c68If11()
	__ractx._ra2079c68If16()
	__ractx._ra2079c68If21()
	__ractx._ra2079c68Step26()
	__ractx._ra2079c68If27()
	__ractx._ra2079c68If31()
	__ractx._ra2079c68Step36()
	__ractx._ra2079c68If37()
	__ractx._ra2079c68Step41()
	__ractx._ra2079c68If42()
	__ractx._ra2079c68Step46()
	__ractx._ra2079c68If47()
	__ractx._ra2079c68If51()
	__ractx._ra2079c68If55()
}

var _ra2079c68Return = &struct{}{}

type _ra2079c68Loop struct {
	id        int
	breakLoop bool
}

func _ra2079c68RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2079c68RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2079c68Return {
		panic(value)
	}
}
func _ra2079c68RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2079c68RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2079c68RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2079c68Loop)
	if !_ra2079c68LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2079c68LoopMatches(signal _ra2079c68Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2079c68All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2079c68Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
