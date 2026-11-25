package perm

func (__ractx *_ra94360514Ctx) _ra94360514Then17() {
	__ractx._ra94360514Step18()
}
func (__ractx *_ra94360514Ctx) _ra94360514If15() {
	if __ractx._ra94360514Cond16() {
		__ractx._ra94360514Then17()
	}
}
func (__ractx *_ra94360514Ctx) _ra94360514Cond20() bool {
	return __ractx.v2.Digest() == __ractx.v1.Digest()
}
func (__ractx *_ra94360514Ctx) _ra94360514Step22() {
	__ractx.v0.Fatal("rebinding the child session should change the digest")
}
func (__ractx *_ra94360514Ctx) _ra94360514Then21() {
	__ractx._ra94360514Step22()
}
func (__ractx *_ra94360514Ctx) _ra94360514If19() {
	if __ractx._ra94360514Cond20() {
		__ractx._ra94360514Then21()
	}
}
func (__ractx *_ra94360514Ctx) _ra94360514Cond24() bool {
	return len(__ractx.v2.Kinds()) != len(__ractx.v1.Kinds())
}
func (__ractx *_ra94360514Ctx) _ra94360514Step26() {
	__ractx.v0.Fatalf("kinds should stay unchanged when delegate removal is not req"+
		"uested: parent %v, child %v", __ractx.v1.Kinds(), __ractx.v2.Kinds())
}
func (__ractx *_ra94360514Ctx) _ra94360514Then25() {
	__ractx._ra94360514Step26()
}
func (__ractx *_ra94360514Ctx) _ra94360514If23() {
	if __ractx._ra94360514Cond24() {
		__ractx._ra94360514Then25()
	}
}
func (__ractx *_ra94360514Ctx) execute() {
	__ractx._ra94360514Step1()
	__ractx._ra94360514Step2()
	__ractx._ra94360514If3()
	__ractx._ra94360514If7()
	__ractx._ra94360514If11()
	__ractx._ra94360514If15()
	__ractx._ra94360514If19()
	__ractx._ra94360514If23()
}

var _ra94360514Return = &struct{}{}

type _ra94360514Loop struct {
	id        int
	breakLoop bool
}

func _ra94360514RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra94360514RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra94360514Return {
		panic(value)
	}
}
func _ra94360514RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra94360514RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra94360514RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra94360514Loop)
	if !_ra94360514LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra94360514LoopMatches(signal _ra94360514Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
