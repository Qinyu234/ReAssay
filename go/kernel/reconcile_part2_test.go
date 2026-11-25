package kernel

func (__ractx *_raecef5c2aCtx) _raecef5c2aIf16() {
	if __ractx._raecef5c2aCond17() {
		__ractx._raecef5c2aThen18()
	}
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond21() bool {
	return __ractx.v3.Time == 0
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep23() {
	__ractx.v0.Fatal("baseline time must not be 0")
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen22() {
	__ractx._raecef5c2aStep23()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIf20() {
	if __ractx._raecef5c2aCond21() {
		__ractx._raecef5c2aThen22()
	}
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep24() {
	__ractx.v5, __ractx.v4 = __ractx.v1.Chain().Records()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond26() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep28() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen27() {
	__ractx._raecef5c2aStep28()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIf25() {
	if __ractx._raecef5c2aCond26() {
		__ractx._raecef5c2aThen27()
	}
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aCond30() bool {
	return len(__ractx.v5) != 1
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aStep32() {
	__ractx.v0.Fatalf("the chain should contain only the save record, actual %d", len(__ractx.v5))
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aThen31() {
	__ractx._raecef5c2aStep32()
}
func (__ractx *_raecef5c2aCtx) _raecef5c2aIf29() {
	if __ractx._raecef5c2aCond30() {
		__ractx._raecef5c2aThen31()
	}
}
func (__ractx *_raecef5c2aCtx) execute() {
	__ractx._raecef5c2aStep1()
	__ractx._raecef5c2aIf2()
	__ractx._raecef5c2aStep7()
	__ractx._raecef5c2aIf8()
	__ractx._raecef5c2aIf12()
	__ractx._raecef5c2aIf16()
	__ractx._raecef5c2aIf20()
	__ractx._raecef5c2aStep24()
	__ractx._raecef5c2aIf25()
	__ractx._raecef5c2aIf29()
}

var _raecef5c2aReturn = &struct{}{}

type _raecef5c2aLoop struct {
	id        int
	breakLoop bool
}

func _raecef5c2aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raecef5c2aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raecef5c2aReturn {
		panic(value)
	}
}
