package filesystem

import "context"

func (__ractx *_ra64240a96Ctx) _ra64240a96Step2() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "cat missing.txt && ( echo x > a.txt ) || echo fallback > b.txt", "")
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Cond4() bool {
	return __ractx.v3.Exit != 0
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Step6() {
	__ractx.v0.Fatalf("exit = %d, err = %v", __ractx.v3.Exit, __ractx.v3.Err)
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Then5() {
	__ractx._ra64240a96Step6()
}
func (__ractx *_ra64240a96Ctx) _ra64240a96If3() {
	if __ractx._ra64240a96Cond4() {
		__ractx._ra64240a96Then5()
	}
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Cond8() bool {
	return __ractx.v4
}
func (__ractx *_ra64240a96Ctx) _ra64240a96IfInit9() {
	__ractx.v4, _ = __ractx.v2.ExistsFile("a.txt")
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Step11() {
	__ractx.v0.Fatal("the skipped group ran")
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Then10() {
	__ractx._ra64240a96Step11()
}
func (__ractx *_ra64240a96Ctx) _ra64240a96If7() {
	__ractx._ra64240a96IfInit9()
	if __ractx._ra64240a96Cond8() {
		__ractx._ra64240a96Then10()
	}
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Cond13() bool {
	return __ractx.v6 != nil || __ractx.v5 != "fallback\n"
}
func (__ractx *_ra64240a96Ctx) _ra64240a96IfInit14() {
	__ractx.v5, __ractx.v6 = __ractx.v2.Read("b.txt")
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Step16() {
	__ractx.v0.Fatalf("b.txt = %q, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra64240a96Ctx) _ra64240a96Then15() {
	__ractx._ra64240a96Step16()
}
func (__ractx *_ra64240a96Ctx) _ra64240a96If12() {
	__ractx._ra64240a96IfInit14()
	if __ractx._ra64240a96Cond13() {
		__ractx._ra64240a96Then15()
	}
}
func (__ractx *_ra64240a96Ctx) execute() {
	__ractx._ra64240a96Step1()
	__ractx._ra64240a96Step2()
	__ractx._ra64240a96If3()
	__ractx._ra64240a96If7()
	__ractx._ra64240a96If12()
}

var _ra64240a96Return = &struct{}{}

type _ra64240a96Loop struct {
	id        int
	breakLoop bool
}

func _ra64240a96RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra64240a96RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra64240a96Return {
		panic(value)
	}
}
