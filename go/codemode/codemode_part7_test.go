package codemode

func (__ractx *_ra7630a84aCtx) _ra7630a84aStep1() {
	__ractx.v1, __ractx.v2 = Compile("user-1", "echo hi > a.txt")
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aThen4() {
	__ractx._ra7630a84aStep5()
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aIf2() {
	if __ractx._ra7630a84aCond3() {
		__ractx._ra7630a84aThen4()
	}
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aStep6() {
	__ractx.v3 = __ractx.v1.Stages()
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aStep7() {
	__ractx.v3[0].UserID = "forged"
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aStep8() {
	__ractx.v3[0].Effects[0].Path = "forged.txt"
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aStep9() {
	__ractx.v4 = __ractx.v1.Stages()[0]
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aCond11() bool {
	return __ractx.v4.UserID != "user-1" || __ractx.v4.Effects[0].Path != "a.txt"
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aStep13() {
	__ractx.v0.Fatalf("program mutated through Stages: %+v", __ractx.v4)
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aThen12() {
	__ractx._ra7630a84aStep13()
}
func (__ractx *_ra7630a84aCtx) _ra7630a84aIf10() {
	if __ractx._ra7630a84aCond11() {
		__ractx._ra7630a84aThen12()
	}
}
func (__ractx *_ra7630a84aCtx) execute() {
	__ractx._ra7630a84aStep1()
	__ractx._ra7630a84aIf2()
	__ractx._ra7630a84aStep6()
	__ractx._ra7630a84aStep7()
	__ractx._ra7630a84aStep8()
	__ractx._ra7630a84aStep9()
	__ractx._ra7630a84aIf10()
}

var _ra7630a84aReturn = &struct{}{}

type _ra7630a84aLoop struct {
	id        int
	breakLoop bool
}

func _ra7630a84aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7630a84aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7630a84aReturn {
		panic(value)
	}
}
func _ra7630a84aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7630a84aRecoverLoop(id, recover())
	}()
	fn()
	return
}
