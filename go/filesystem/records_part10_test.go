package filesystem

func (__ractx *_ra89381950Ctx) _ra89381950Then19() {
	__ractx._ra89381950Step20()
}
func (__ractx *_ra89381950Ctx) _ra89381950If16() {
	__ractx._ra89381950IfInit18()
	if __ractx._ra89381950Cond17() {
		__ractx._ra89381950Then19()
	}
}
func (__ractx *_ra89381950Ctx) _ra89381950Cond22() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra89381950Ctx) _ra89381950IfInit23() {
	_, __ractx.v7, __ractx.v8 = __ractx.v3.Interrupted()
}
func (__ractx *_ra89381950Ctx) _ra89381950Step25() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra89381950Ctx) _ra89381950Then24() {
	__ractx._ra89381950Step25()
}
func (__ractx *_ra89381950Ctx) _ra89381950If21() {
	__ractx._ra89381950IfInit23()
	if __ractx._ra89381950Cond22() {
		__ractx._ra89381950Then24()
		return
	} else {
		__ractx._ra89381950Else26()
	}
}
func (__ractx *_ra89381950Ctx) _ra89381950Cond28() bool {
	return __ractx.v7
}
func (__ractx *_ra89381950Ctx) _ra89381950Step30() {
	__ractx.v0.Fatal("pending.json remained after a successful rollback")
}
func (__ractx *_ra89381950Ctx) _ra89381950Then29() {
	__ractx._ra89381950Step30()
}
func (__ractx *_ra89381950Ctx) _ra89381950If27() {
	if __ractx._ra89381950Cond28() {
		__ractx._ra89381950Then29()
	}
}
func (__ractx *_ra89381950Ctx) _ra89381950Else26() {
	__ractx._ra89381950If27()
}
func (__ractx *_ra89381950Ctx) execute() {
	__ractx._ra89381950Step1()
	__ractx._ra89381950If2()
	__ractx._ra89381950Step7()
	__ractx._ra89381950If8()
	__ractx._ra89381950If12()
	__ractx._ra89381950If16()
	__ractx._ra89381950If21()
}

var _ra89381950Return = &struct{}{}

type _ra89381950Loop struct {
	id        int
	breakLoop bool
}

func _ra89381950RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra89381950RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra89381950Return {
		panic(value)
	}
}
func _ra89381950RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra89381950RecoverLoop(id, recover())
	}()
	fn()
	return
}
