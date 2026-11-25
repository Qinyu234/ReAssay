package world

func (__ractx *_rab0520a13Ctx) _rab0520a13Then62() {
	__ractx._rab0520a13Step63()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If60() {
	if __ractx._rab0520a13Cond61() {
		__ractx._rab0520a13Then62()
	}
}
func (__ractx *_rab0520a13Ctx) execute() {
	__ractx._rab0520a13Step1()
	__ractx._rab0520a13If2()
	__ractx._rab0520a13Step6()
	__ractx._rab0520a13If7()
	__ractx._rab0520a13Step12()
	__ractx._rab0520a13If13()
	__ractx._rab0520a13If17()
	__ractx._rab0520a13Step22()
	__ractx._rab0520a13If23()
	__ractx._rab0520a13Step27()
	__ractx._rab0520a13If28()
	__ractx._rab0520a13If32()
	__ractx._rab0520a13If36()
	__ractx._rab0520a13If41()
	__ractx._rab0520a13Step46()
	__ractx._rab0520a13If47()
	__ractx._rab0520a13If51()
	__ractx._rab0520a13Step55()
	__ractx._rab0520a13If56()
	__ractx._rab0520a13If60()
}

var _rab0520a13Return = &struct{}{}

type _rab0520a13Loop struct {
	id        int
	breakLoop bool
}

func _rab0520a13RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab0520a13RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab0520a13Return {
		panic(value)
	}
}
func _rab0520a13RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab0520a13RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab0520a13RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab0520a13Loop)
	if !_rab0520a13LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab0520a13LoopMatches(signal _rab0520a13Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab0520a13All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab0520a13Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
