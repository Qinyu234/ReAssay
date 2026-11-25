package world

type _ra591b233Ctx struct {
	v0     []string
	v1     []string
	t2     bool
	v3     int
	defers []func()
	t5     []string
}

func (__ractx *_ra591b233Ctx) _ra591b233Cond2() bool {
	return len(__ractx.v0) != len(__ractx.v1)
}
func (__ractx *_ra591b233Ctx) _ra591b233Then3() {
	{
		__ractx.t2 = false
		panic(_ra591b233Return)
	}
}
func (__ractx *_ra591b233Ctx) _ra591b233If1() {
	if __ractx._ra591b233Cond2() {
		__ractx._ra591b233Then3()
	}
}
func (__ractx *_ra591b233Ctx) _ra591b233RangeValue5() {
	__ractx.t5 = __ractx.v0
}
func (__ractx *_ra591b233Ctx) _ra591b233Cond8() bool {
	return __ractx.v0[__ractx.v3] != __ractx.v1[__ractx.v3]
}
func (__ractx *_ra591b233Ctx) _ra591b233Then9() {
	{
		__ractx.t2 = false
		panic(_ra591b233Return)
	}
}
func (__ractx *_ra591b233Ctx) _ra591b233If7() {
	if __ractx._ra591b233Cond8() {
		__ractx._ra591b233Then9()
	}
}
func (__ractx *_ra591b233Ctx) _ra591b233Loop6() {
	__ractx._ra591b233If7()
}
func (__ractx *_ra591b233Ctx) _ra591b233Range4() {
	__ractx._ra591b233RangeValue5()
	for __ractx.v3 = range __ractx.t5 {
		if _ra591b233RunLoop(1, func() {
			__ractx._ra591b233Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra591b233Ctx) execute() {
	__ractx._ra591b233If1()
	__ractx._ra591b233Range4()
	{
		__ractx.t2 = true
		panic(_ra591b233Return)
	}
}

var _ra591b233Return = &struct{}{}

type _ra591b233Loop struct {
	id        int
	breakLoop bool
}

func _ra591b233RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra591b233RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra591b233Return {
		panic(value)
	}
}
func _ra591b233RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra591b233RecoverLoop(id, recover())
	}()
	fn()
	return
}
