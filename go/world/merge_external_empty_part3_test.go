package world

func (__ractx *_ra87e571c7Ctx) _ra87e571c7If37() {
	if __ractx._ra87e571c7Cond38() {
		__ractx._ra87e571c7Then39()
	}
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Cond42() bool {
	return string(__ractx.v9) != "abc"
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Step44() {
	__ractx.v0.Fatalf("after undo = %q", __ractx.v9)
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7Then43() {
	__ractx._ra87e571c7Step44()
}
func (__ractx *_ra87e571c7Ctx) _ra87e571c7If41() {
	if __ractx._ra87e571c7Cond42() {
		__ractx._ra87e571c7Then43()
	}
}
func (__ractx *_ra87e571c7Ctx) execute() {
	__ractx._ra87e571c7Step1()
	__ractx._ra87e571c7If2()
	__ractx._ra87e571c7Step7()
	__ractx._ra87e571c7If8()
	__ractx._ra87e571c7If12()
	__ractx._ra87e571c7Step17()
	__ractx._ra87e571c7If18()
	__ractx._ra87e571c7Step22()
	__ractx._ra87e571c7If23()
	__ractx._ra87e571c7If27()
	__ractx._ra87e571c7If31()
	__ractx._ra87e571c7Step36()
	__ractx._ra87e571c7If37()
	__ractx._ra87e571c7If41()
}

var _ra87e571c7Return = &struct{}{}

type _ra87e571c7Loop struct {
	id        int
	breakLoop bool
}

func _ra87e571c7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra87e571c7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra87e571c7Return {
		panic(value)
	}
}
func _ra87e571c7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra87e571c7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra87e571c7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra87e571c7Loop)
	if !_ra87e571c7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra87e571c7LoopMatches(signal _ra87e571c7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra87e571c7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra87e571c7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
