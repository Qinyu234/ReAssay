package world

func (__ractx *_ra26e5d688Ctx) _ra26e5d688Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Then10() {
	__ractx._ra26e5d688Step11()
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688If7() {
	__ractx._ra26e5d688IfInit9()
	if __ractx._ra26e5d688Cond8() {
		__ractx._ra26e5d688Then10()
	}
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Cond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688IfInit14() {
	__ractx.v4 = __ractx.v1.RemoveDir("d")
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Step16() {
	__ractx.v0.Fatalf("rmdir after rm: %v", __ractx.v4)
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688Then15() {
	__ractx._ra26e5d688Step16()
}
func (__ractx *_ra26e5d688Ctx) _ra26e5d688If12() {
	__ractx._ra26e5d688IfInit14()
	if __ractx._ra26e5d688Cond13() {
		__ractx._ra26e5d688Then15()
	}
}
func (__ractx *_ra26e5d688Ctx) execute() {
	__ractx._ra26e5d688Step1()
	__ractx._ra26e5d688If2()
	__ractx._ra26e5d688If7()
	__ractx._ra26e5d688If12()
}

var _ra26e5d688Return = &struct{}{}

type _ra26e5d688Loop struct {
	id        int
	breakLoop bool
}

func _ra26e5d688RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra26e5d688RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra26e5d688Return {
		panic(value)
	}
}
func _ra26e5d688RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra26e5d688RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra26e5d688RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra26e5d688Loop)
	if !_ra26e5d688LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra26e5d688LoopMatches(signal _ra26e5d688Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra26e5d688All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
