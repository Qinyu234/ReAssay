package world

func (__ractx *_rac39258b6Ctx) execute() {
	__ractx._rac39258b6Step1()
	__ractx._rac39258b6If2()
	__ractx._rac39258b6Step7()
	__ractx._rac39258b6If8()
	__ractx._rac39258b6If12()
	__ractx._rac39258b6Step17()
	__ractx._rac39258b6If18()
	__ractx._rac39258b6Step22()
	__ractx._rac39258b6If23()
	__ractx._rac39258b6If27()
	__ractx._rac39258b6Step31()
	__ractx._rac39258b6If32()
	__ractx._rac39258b6If36()
	__ractx._rac39258b6If40()
	__ractx._rac39258b6Step45()
	__ractx._rac39258b6If46()
	__ractx._rac39258b6If50()
	__ractx._rac39258b6If54()
}

var _rac39258b6Return = &struct{}{}

type _rac39258b6Loop struct {
	id        int
	breakLoop bool
}

func _rac39258b6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac39258b6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac39258b6Return {
		panic(value)
	}
}
func _rac39258b6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac39258b6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac39258b6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac39258b6Loop)
	if !_rac39258b6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac39258b6LoopMatches(signal _rac39258b6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac39258b6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac39258b6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
