package hlc

func (__ractx *_racd4ee3e4Ctx) execute() {
	__ractx._racd4ee3e4Step1()
	__ractx._racd4ee3e4Range2()
	__ractx._racd4ee3e4Range18()
	__ractx._racd4ee3e4Step32()
	__ractx._racd4ee3e4Step33()
	__ractx._racd4ee3e4If34()
	__ractx._racd4ee3e4If38()
	__ractx._racd4ee3e4Step42()
	__ractx._racd4ee3e4For43()
}

var _racd4ee3e4Return = &struct{}{}

type _racd4ee3e4Loop struct {
	id        int
	breakLoop bool
}

func _racd4ee3e4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racd4ee3e4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racd4ee3e4Return {
		panic(value)
	}
}
func _racd4ee3e4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racd4ee3e4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racd4ee3e4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racd4ee3e4Loop)
	if !_racd4ee3e4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racd4ee3e4LoopMatches(signal _racd4ee3e4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racd4ee3e4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racd4ee3e4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
