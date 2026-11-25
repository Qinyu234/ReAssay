package hlc

func (__ractx *_rafd56ef60Ctx) execute() {
	__ractx._rafd56ef60Step1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rafd56ef60If2()
	__ractx._rafd56ef60Step5()
	__ractx._rafd56ef60If6()
	__ractx._rafd56ef60Step9()
	__ractx._rafd56ef60If10()
	{
		__ractx.t1 = nil
		panic(_rafd56ef60Return)
	}
}

var _rafd56ef60Return = &struct{}{}

type _rafd56ef60Loop struct {
	id        int
	breakLoop bool
}

func _rafd56ef60RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafd56ef60RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafd56ef60Return {
		panic(value)
	}
}
func _rafd56ef60RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafd56ef60RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafd56ef60RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafd56ef60Loop)
	if !_rafd56ef60LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafd56ef60LoopMatches(signal _rafd56ef60Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafd56ef60All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafd56ef60Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
