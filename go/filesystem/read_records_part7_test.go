package filesystem

func (__ractx *_rad2595819Ctx) _rad2595819Step7() {
	__ractx.v0.Fatalf("cat missing should fail: exit=%d err=%v", __ractx.v4.Exit, __ractx.v4.Err)
}
func (__ractx *_rad2595819Ctx) _rad2595819Then6() {
	__ractx._rad2595819Step7()
}
func (__ractx *_rad2595819Ctx) _rad2595819If4() {
	if __ractx._rad2595819Cond5() {
		__ractx._rad2595819Then6()
	}
}
func (__ractx *_rad2595819Ctx) _rad2595819Cond9() bool {
	return len(__ractx.v4.Reads) != 0
}
func (__ractx *_rad2595819Ctx) _rad2595819Step11() {
	__ractx.v0.Fatalf("a missing path was recorded as a read: %+v", __ractx.v4.Reads)
}
func (__ractx *_rad2595819Ctx) _rad2595819Then10() {
	__ractx._rad2595819Step11()
}
func (__ractx *_rad2595819Ctx) _rad2595819If8() {
	if __ractx._rad2595819Cond9() {
		__ractx._rad2595819Then10()
	}
}
func (__ractx *_rad2595819Ctx) _rad2595819Cond13() bool {
	return __ractx.v5 != __ractx.v3
}
func (__ractx *_rad2595819Ctx) _rad2595819IfInit14() {
	__ractx.v5 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_rad2595819Ctx) _rad2595819Step16() {
	__ractx.v0.Fatalf("chain changed: %d -> %d", __ractx.v3, __ractx.v5)
}
func (__ractx *_rad2595819Ctx) _rad2595819Then15() {
	__ractx._rad2595819Step16()
}
func (__ractx *_rad2595819Ctx) _rad2595819If12() {
	__ractx._rad2595819IfInit14()
	if __ractx._rad2595819Cond13() {
		__ractx._rad2595819Then15()
	}
}
func (__ractx *_rad2595819Ctx) execute() {
	__ractx._rad2595819Step1()
	__ractx._rad2595819Step2()
	__ractx._rad2595819Step3()
	__ractx._rad2595819If4()
	__ractx._rad2595819If8()
	__ractx._rad2595819If12()
}

var _rad2595819Return = &struct{}{}

type _rad2595819Loop struct {
	id        int
	breakLoop bool
}

func _rad2595819RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad2595819RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad2595819Return {
		panic(value)
	}
}
func _rad2595819RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad2595819RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad2595819RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad2595819Loop)
	if !_rad2595819LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
