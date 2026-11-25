package modelserver

func (__ractx *_ra44162079Ctx) _ra44162079Cond14() bool {
	return !__ractx.v5.leader
}
func (__ractx *_ra44162079Ctx) _ra44162079Step16() {
	__ractx.v8, __ractx.v9 = waitFlight(__ractx.v2.Context(), __ractx.v5.pending)
}
func (__ractx *_ra44162079Ctx) _ra44162079Cond18() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra44162079Ctx) _ra44162079Step20() {
	writeServiceError(__ractx.v1, __ractx.v9)
}
func (__ractx *_ra44162079Ctx) _ra44162079Then19() {
	__ractx._ra44162079Step20()
	{
		panic(_ra44162079Return)
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079If17() {
	if __ractx._ra44162079Cond18() {
		__ractx._ra44162079Then19()
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079Step21() {
	__ractx.v10 = __ractx.v8.Response
}
func (__ractx *_ra44162079Ctx) _ra44162079Step22() {
	__ractx.v10.Replayed = true
}
func (__ractx *_ra44162079Ctx) _ra44162079Step23() {
	__ractx.v0.emit(__ractx.v1, __ractx.v3, __ractx.v10, __ractx.v8.Deltas)
}
func (__ractx *_ra44162079Ctx) _ra44162079Then15() {
	__ractx._ra44162079Step16()
	__ractx._ra44162079If17()
	__ractx._ra44162079Step21()
	__ractx._ra44162079Step22()
	__ractx._ra44162079Step23()
	{
		panic(_ra44162079Return)
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079If13() {
	if __ractx._ra44162079Cond14() {
		__ractx._ra44162079Then15()
	}
}
func (__ractx *_ra44162079Ctx) _ra44162079Step24() {
	__ractx.v0.runChat(__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5.pending)
}
func (__ractx *_ra44162079Ctx) execute() {
	__ractx._ra44162079Step1()
	__ractx._ra44162079Step2()
	__ractx._ra44162079If3()
	__ractx._ra44162079If7()
	__ractx._ra44162079If13()
	__ractx._ra44162079Step24()
}

var _ra44162079Return = &struct{}{}

type _ra44162079Loop struct {
	id        int
	breakLoop bool
}

func _ra44162079RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra44162079RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra44162079Return {
		panic(value)
	}
}
func _ra44162079RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra44162079RecoverLoop(id, recover())
	}()
	fn()
	return
}
