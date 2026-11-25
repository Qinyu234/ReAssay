package filesystem

func (__ractx *_ra55468e04Ctx) _ra55468e04If2() {
	__ractx._ra55468e04IfInit4()
	if __ractx._ra55468e04Cond3() {
		__ractx._ra55468e04Then5()
	}
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Step7() {
	__ractx.v4, __ractx.v5, __ractx.v6 = __ractx.v2.Tail()
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Cond9() bool {
	return __ractx.v6 != nil || !__ractx.v5
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Step11() {
	__ractx.v0.Fatalf("tail: ok=%v err=%v", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Then10() {
	__ractx._ra55468e04Step11()
}
func (__ractx *_ra55468e04Ctx) _ra55468e04If8() {
	if __ractx._ra55468e04Cond9() {
		__ractx._ra55468e04Then10()
	}
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Cond13() bool {
	return __ractx.v4.Call != "c2"
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Step15() {
	__ractx.v0.Fatalf("chain tail call = %q, want c2", __ractx.v4.Call)
}
func (__ractx *_ra55468e04Ctx) _ra55468e04Then14() {
	__ractx._ra55468e04Step15()
}
func (__ractx *_ra55468e04Ctx) _ra55468e04If12() {
	if __ractx._ra55468e04Cond13() {
		__ractx._ra55468e04Then14()
	}
}
func (__ractx *_ra55468e04Ctx) execute() {
	__ractx._ra55468e04Step1()
	__ractx._ra55468e04If2()
	__ractx._ra55468e04Step7()
	__ractx._ra55468e04If8()
	__ractx._ra55468e04If12()
}

var _ra55468e04Return = &struct{}{}

type _ra55468e04Loop struct {
	id        int
	breakLoop bool
}

func _ra55468e04RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra55468e04RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra55468e04Return {
		panic(value)
	}
}
func _ra55468e04RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra55468e04RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra55468e04RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra55468e04Loop)
	if !_ra55468e04LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra55468e04LoopMatches(signal _ra55468e04Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
