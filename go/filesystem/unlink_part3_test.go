package filesystem

func (__ractx *_ra2b865875Ctx) _ra2b865875If2() {
	__ractx._ra2b865875IfInit4()
	if __ractx._ra2b865875Cond3() {
		__ractx._ra2b865875Then5()
	}
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Step7() {
	__ractx.v5, __ractx.v6 = __ractx.v2.ReadBytes("d")
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Step11() {
	__ractx.v0.Fatalf("cannot read d after undo: %v", __ractx.v6)
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Then10() {
	__ractx._ra2b865875Step11()
}
func (__ractx *_ra2b865875Ctx) _ra2b865875If8() {
	if __ractx._ra2b865875Cond9() {
		__ractx._ra2b865875Then10()
	}
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Cond13() bool {
	return string(__ractx.v5) != "old\n"
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Step15() {
	__ractx.v0.Fatalf("content is wrong after undo: %q, should be %q", __ractx.v5, "old\n")
}
func (__ractx *_ra2b865875Ctx) _ra2b865875Then14() {
	__ractx._ra2b865875Step15()
}
func (__ractx *_ra2b865875Ctx) _ra2b865875If12() {
	if __ractx._ra2b865875Cond13() {
		__ractx._ra2b865875Then14()
	}
}
func (__ractx *_ra2b865875Ctx) execute() {
	__ractx._ra2b865875Step1()
	__ractx._ra2b865875If2()
	__ractx._ra2b865875Step7()
	__ractx._ra2b865875If8()
	__ractx._ra2b865875If12()
}

var _ra2b865875Return = &struct{}{}

type _ra2b865875Loop struct {
	id        int
	breakLoop bool
}

func _ra2b865875RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2b865875RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2b865875Return {
		panic(value)
	}
}
func _ra2b865875RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2b865875RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2b865875RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2b865875Loop)
	if !_ra2b865875LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2b865875LoopMatches(signal _ra2b865875Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
