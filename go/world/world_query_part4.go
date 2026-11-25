package world

func (__ractx *_ra17ec3522Ctx) _ra17ec3522If18() {
	__ractx._ra17ec3522IfInit20()
	if __ractx._ra17ec3522Cond19() {
		__ractx._ra17ec3522Then21()
	}
}
func (__ractx *_ra17ec3522Ctx) execute() {
	__ractx._ra17ec3522If1()
	__ractx._ra17ec3522Step4()
	__ractx._ra17ec3522If5()
	__ractx._ra17ec3522Step11()
	__ractx._ra17ec3522If12()
	__ractx._ra17ec3522If15()
	__ractx._ra17ec3522If18()
	{
		__ractx.t2, __ractx.t3 = true, nil
		panic(_ra17ec3522Return)
	}
}

var _ra17ec3522Return = &struct{}{}

type _ra17ec3522Loop struct {
	id        int
	breakLoop bool
}

func _ra17ec3522RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra17ec3522RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra17ec3522Return {
		panic(value)
	}
}
func _ra17ec3522RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra17ec3522RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra17ec3522RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra17ec3522Loop)
	if !_ra17ec3522LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra17ec3522LoopMatches(signal _ra17ec3522Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra17ec3522All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra17ec3522Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
