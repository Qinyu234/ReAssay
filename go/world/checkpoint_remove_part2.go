package world

func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Case15() {
	if __ractx._ra3dacbe53Case3() {
		__ractx._ra3dacbe53CaseBody4()
		return
	} else {
		__ractx._ra3dacbe53Case14()
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Switch2() {
	__ractx.t5 = __ractx.v2.Kind
	__ractx._ra3dacbe53Case15()
}
func (__ractx *_ra3dacbe53Ctx) execute() {
	__ractx._ra3dacbe53Step1()
	__ractx._ra3dacbe53Switch2()
}

var _ra3dacbe53Return = &struct{}{}

type _ra3dacbe53Loop struct {
	id        int
	breakLoop bool
}

func _ra3dacbe53RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3dacbe53RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3dacbe53Return {
		panic(value)
	}
}
func _ra3dacbe53RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3dacbe53RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3dacbe53RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3dacbe53Loop)
	if !_ra3dacbe53LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3dacbe53LoopMatches(signal _ra3dacbe53Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3dacbe53All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3dacbe53Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
