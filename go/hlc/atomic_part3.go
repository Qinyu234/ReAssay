package hlc

import "os"

func (__ractx *_ra252e6061Ctx) execute() {
	__ractx._ra252e6061Step1()
	__ractx._ra252e6061If2()
	__ractx._ra252e6061Step5()
	{
		deferFn := func() {
			if __ractx.v2 != nil {
				_ = os.Remove(__ractx.v5)
			}
		}
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra252e6061If6()
	__ractx._ra252e6061If11()
	__ractx._ra252e6061If16()
	__ractx._ra252e6061If20()
	__ractx._ra252e6061If24()
	{
		__ractx.v2 = nil
		panic(_ra252e6061Return)
	}
}

var _ra252e6061Return = &struct{}{}

type _ra252e6061Loop struct {
	id        int
	breakLoop bool
}

func _ra252e6061RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra252e6061RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra252e6061Return {
		panic(value)
	}
}
func _ra252e6061RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra252e6061RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra252e6061RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra252e6061Loop)
	if !_ra252e6061LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra252e6061LoopMatches(signal _ra252e6061Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra252e6061All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra252e6061Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
