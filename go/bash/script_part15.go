package bash

func (__ractx *_ra86432df9Ctx) _ra86432df9For2() {
	for {
		if _ra86432df9RunLoop(1, func() {
			__ractx._ra86432df9Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra86432df9Ctx) execute() {
	{
		__ractx.v7 = *new([]Atom)
	}
	__ractx._ra86432df9Step1()
	__ractx._ra86432df9For2()
}

var _ra86432df9Return = &struct{}{}

type _ra86432df9Loop struct {
	id        int
	breakLoop bool
}

func _ra86432df9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra86432df9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra86432df9Return {
		panic(value)
	}
}
func _ra86432df9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra86432df9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra86432df9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra86432df9Loop)
	if !_ra86432df9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra86432df9LoopMatches(signal _ra86432df9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra86432df9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra86432df9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (p *parser) parseGroup(depth int, op Op, negate bool, current *scope, close Kind) (result1 []Atom, result2 error) {
	__ractx := &_ra19f67c28Ctx{v0: p, v1: depth, v2: op, v3: negate, v4: current, v5: close}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		_ra19f67c28RecoverReturn(value)
	}()
	defer func() {
		_ra19f67c28RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
