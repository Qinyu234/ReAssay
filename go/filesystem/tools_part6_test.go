package filesystem

func (__ractx *_rab43b5118Ctx) _rab43b5118If2() {
	__ractx._rab43b5118IfInit4()
	if __ractx._rab43b5118Cond3() {
		__ractx._rab43b5118Then5()
	}
}
func (__ractx *_rab43b5118Ctx) _rab43b5118Cond8() bool {
	return __ractx.v5 != nil || __ractx.v4 != "x"
}
func (__ractx *_rab43b5118Ctx) _rab43b5118IfInit9() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Read("a/b/c.txt")
}
func (__ractx *_rab43b5118Ctx) _rab43b5118Step11() {
	__ractx.v0.Fatalf("content = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_rab43b5118Ctx) _rab43b5118Then10() {
	__ractx._rab43b5118Step11()
}
func (__ractx *_rab43b5118Ctx) _rab43b5118If7() {
	__ractx._rab43b5118IfInit9()
	if __ractx._rab43b5118Cond8() {
		__ractx._rab43b5118Then10()
	}
}
func (__ractx *_rab43b5118Ctx) execute() {
	__ractx._rab43b5118Step1()
	__ractx._rab43b5118If2()
	__ractx._rab43b5118If7()
}

var _rab43b5118Return = &struct{}{}

type _rab43b5118Loop struct {
	id        int
	breakLoop bool
}

func _rab43b5118RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab43b5118RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab43b5118Return {
		panic(value)
	}
}
func _rab43b5118RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab43b5118RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab43b5118RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab43b5118Loop)
	if !_rab43b5118LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab43b5118LoopMatches(signal _rab43b5118Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab43b5118All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab43b5118Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
