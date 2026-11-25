package filesystem

func (__ractx *_ra7140ef3eCtx) _ra7140ef3eThen17() {
	__ractx._ra7140ef3eStep18()
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIf15() {
	if __ractx._ra7140ef3eCond16() {
		__ractx._ra7140ef3eThen17()
	}
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eCond20() bool {
	return _raAny(func() bool {
		return __ractx.v5.Via != "read"
	}, func() bool {
		return __ractx.v5.Call != ""
	}, func() bool {
		return __ractx.v5.Dir
	})
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep22() {
	__ractx.v0.Fatalf("source is wrong: %+v", __ractx.v5)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eThen21() {
	__ractx._ra7140ef3eStep22()
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIf19() {
	if __ractx._ra7140ef3eCond20() {
		__ractx._ra7140ef3eThen21()
	}
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eCond24() bool {
	return __ractx.v6 != __ractx.v3
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIfInit25() {
	__ractx.v6 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep27() {
	__ractx.v0.Fatalf("read entered the chain: %d -> %d", __ractx.v3, __ractx.v6)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eThen26() {
	__ractx._ra7140ef3eStep27()
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIf23() {
	__ractx._ra7140ef3eIfInit25()
	if __ractx._ra7140ef3eCond24() {
		__ractx._ra7140ef3eThen26()
	}
}
func (__ractx *_ra7140ef3eCtx) execute() {
	__ractx._ra7140ef3eStep1()
	__ractx._ra7140ef3eIf2()
	__ractx._ra7140ef3eIf6()
	__ractx._ra7140ef3eStep10()
	__ractx._ra7140ef3eIf11()
	__ractx._ra7140ef3eIf15()
	__ractx._ra7140ef3eIf19()
	__ractx._ra7140ef3eIf23()
}

var _ra7140ef3eReturn = &struct{}{}

type _ra7140ef3eLoop struct {
	id        int
	breakLoop bool
}

func _ra7140ef3eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7140ef3eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7140ef3eReturn {
		panic(value)
	}
}
func _ra7140ef3eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7140ef3eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7140ef3eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7140ef3eLoop)
	if !_ra7140ef3eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7140ef3eLoopMatches(signal _ra7140ef3eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
