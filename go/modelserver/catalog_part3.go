package modelserver

func (__ractx *_ra2a53b042Ctx) execute() {
	__ractx._ra2a53b042If1()
	__ractx._ra2a53b042If5()
	__ractx._ra2a53b042Step9()
	__ractx._ra2a53b042If10()
	__ractx._ra2a53b042If14()
	{
		__ractx.v5 = *new(catalogRequest)
	}
	__ractx._ra2a53b042If18()
	__ractx._ra2a53b042If23()
	__ractx._ra2a53b042Step27()
	__ractx._ra2a53b042If28()
	__ractx._ra2a53b042Step32()
}

var _ra2a53b042Return = &struct{}{}

type _ra2a53b042Loop struct {
	id        int
	breakLoop bool
}

func _ra2a53b042RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2a53b042RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2a53b042Return {
		panic(value)
	}
}
func _ra2a53b042RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2a53b042RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2a53b042RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2a53b042Loop)
	if !_ra2a53b042LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2a53b042LoopMatches(signal _ra2a53b042Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2a53b042All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2a53b042Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
