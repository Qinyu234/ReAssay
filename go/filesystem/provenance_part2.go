package filesystem

func (__ractx *_ra44260b30Ctx) execute() {
	__ractx._ra44260b30Step1()
	__ractx._ra44260b30If2()
	__ractx._ra44260b30Step6()
	__ractx._ra44260b30Step7()
	__ractx._ra44260b30Step8()
	__ractx._ra44260b30Step9()
	__ractx._ra44260b30If10()
}

var _ra44260b30Return = &struct{}{}

type _ra44260b30Loop struct {
	id        int
	breakLoop bool
}

func _ra44260b30RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra44260b30RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra44260b30Return {
		panic(value)
	}
}
func _ra44260b30RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra44260b30RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra44260b30RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra44260b30Loop)
	if !_ra44260b30LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra44260b30LoopMatches(signal _ra44260b30Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra44260b30All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra44260b30Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
