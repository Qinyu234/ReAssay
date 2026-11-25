package filesystem

func (__ractx *_ra5abb15d9Ctx) execute() {
	__ractx._ra5abb15d9If1()
	__ractx._ra5abb15d9Step4()
	__ractx._ra5abb15d9If5()
	__ractx._ra5abb15d9Range9()
	{
		__ractx.t1 = __ractx.v2
		panic(_ra5abb15d9Return)
	}
}

var _ra5abb15d9Return = &struct{}{}

type _ra5abb15d9Loop struct {
	id        int
	breakLoop bool
}

func _ra5abb15d9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5abb15d9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5abb15d9Return {
		panic(value)
	}
}
func _ra5abb15d9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5abb15d9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5abb15d9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5abb15d9Loop)
	if !_ra5abb15d9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5abb15d9LoopMatches(signal _ra5abb15d9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5abb15d9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5abb15d9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
