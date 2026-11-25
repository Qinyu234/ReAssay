package filesystem

func (__ractx *_raadf2bf33Ctx) _raadf2bf33If2() {
	__ractx._raadf2bf33IfInit4()
	if __ractx._raadf2bf33Cond3() {
		__ractx._raadf2bf33Then5()
	}
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Cond8() bool {
	return __ractx.v3 != "2 a\n1 b\n1 c\n"
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33IfInit9() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "cat a.txt | sort | uniq -c").Output
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Step11() {
	__ractx.v0.Fatalf("uniq -c = %q", __ractx.v3)
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Then10() {
	__ractx._raadf2bf33Step11()
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33If7() {
	__ractx._raadf2bf33IfInit9()
	if __ractx._raadf2bf33Cond8() {
		__ractx._raadf2bf33Then10()
	}
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Cond13() bool {
	return __ractx.v4 != "2\n"
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33IfInit14() {
	__ractx.v4 = runScript(__ractx.v0, __ractx.v1, "cat a.txt | grep a | wc -l").Output
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Step16() {
	__ractx.v0.Fatalf("grep|wc = %q", __ractx.v4)
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33Then15() {
	__ractx._raadf2bf33Step16()
}
func (__ractx *_raadf2bf33Ctx) _raadf2bf33If12() {
	__ractx._raadf2bf33IfInit14()
	if __ractx._raadf2bf33Cond13() {
		__ractx._raadf2bf33Then15()
	}
}
func (__ractx *_raadf2bf33Ctx) execute() {
	__ractx._raadf2bf33Step1()
	__ractx._raadf2bf33If2()
	__ractx._raadf2bf33If7()
	__ractx._raadf2bf33If12()
}

var _raadf2bf33Return = &struct{}{}

type _raadf2bf33Loop struct {
	id        int
	breakLoop bool
}

func _raadf2bf33RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raadf2bf33RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raadf2bf33Return {
		panic(value)
	}
}
func _raadf2bf33RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raadf2bf33RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raadf2bf33RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raadf2bf33Loop)
	if !_raadf2bf33LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raadf2bf33LoopMatches(signal _raadf2bf33Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
