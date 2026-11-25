package codemode

func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step6() {
	__ractx.v3, __ractx.v2 = Compile("user-2", "echo hi > a.txt")
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Then9() {
	__ractx._ra65e486b3Step10()
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3If7() {
	if __ractx._ra65e486b3Cond8() {
		__ractx._ra65e486b3Then9()
	}
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step11() {
	__ractx.v4, __ractx.v2 = Compile("user-1", "echo bye > a.txt")
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Cond13() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step15() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Then14() {
	__ractx._ra65e486b3Step15()
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3If12() {
	if __ractx._ra65e486b3Cond13() {
		__ractx._ra65e486b3Then14()
	}
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Cond17() bool {
	return __ractx.v1.Digest() == __ractx.v3.Digest() || __ractx.v1.Digest() == __ractx.v4.Digest()
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step19() {
	__ractx.v0.Fatal("digest must bind both user_id and source")
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Then18() {
	__ractx._ra65e486b3Step19()
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3If16() {
	if __ractx._ra65e486b3Cond17() {
		__ractx._ra65e486b3Then18()
	}
}
func (__ractx *_ra65e486b3Ctx) execute() {
	__ractx._ra65e486b3Step1()
	__ractx._ra65e486b3If2()
	__ractx._ra65e486b3Step6()
	__ractx._ra65e486b3If7()
	__ractx._ra65e486b3Step11()
	__ractx._ra65e486b3If12()
	__ractx._ra65e486b3If16()
}

var _ra65e486b3Return = &struct{}{}

type _ra65e486b3Loop struct {
	id        int
	breakLoop bool
}

func _ra65e486b3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra65e486b3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra65e486b3Return {
		panic(value)
	}
}
func _ra65e486b3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra65e486b3RecoverLoop(id, recover())
	}()
	fn()
	return
}
