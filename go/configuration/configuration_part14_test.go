package configuration_test

func (__ractx *_ra140a670Ctx) execute() {
	__ractx._ra140a670Step1()
	__ractx._ra140a670Step2()
	__ractx._ra140a670If3()
	__ractx._ra140a670Step7()
	__ractx._ra140a670Step8()
	__ractx._ra140a670Step9()
	__ractx._ra140a670Step10()
	__ractx._ra140a670Step11()
	__ractx._ra140a670If12()
	__ractx._ra140a670If16()
	__ractx._ra140a670If20()
	__ractx._ra140a670If24()
	__ractx._ra140a670Step28()
	__ractx._ra140a670If29()
	__ractx._ra140a670If33()
	__ractx._ra140a670Step37()
	__ractx._ra140a670If38()
	__ractx._ra140a670If42()
	__ractx._ra140a670Step46()
	__ractx._ra140a670If47()
	__ractx._ra140a670If51()
	__ractx._ra140a670If55()
	__ractx._ra140a670If60()
	__ractx._ra140a670Step65()
	__ractx._ra140a670If66()
	__ractx._ra140a670If70()
	__ractx._ra140a670If74()
}

var _ra140a670Return = &struct{}{}

type _ra140a670Loop struct {
	id        int
	breakLoop bool
}

func _ra140a670RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra140a670RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra140a670Return {
		panic(value)
	}
}
func _ra140a670RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra140a670RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra140a670RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra140a670Loop)
	if !_ra140a670LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra140a670LoopMatches(signal _ra140a670Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra140a670All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra140a670Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
