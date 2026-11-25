package world

func (w *World) snapshot() (result1 map[string][]byte, result2 error) {
	__ractx := &_ra55317267Ctx{v0: w}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra55317267RecoverReturn(value)
	}()
	defer func() {
		_ra55317267RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra55317267Ctx struct {
	v0     *World
	t1     map[string][]byte
	t2     error
	v3     []string
	v4     error
	v5     map[string][]byte
	v6     string
	v7     []byte
	v8     error
	defers []func()
	t10    []string
}

func (__ractx *_ra55317267Ctx) _ra55317267Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.List()
}
func (__ractx *_ra55317267Ctx) _ra55317267Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra55317267Ctx) _ra55317267Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra55317267Return)
	}
}
func (__ractx *_ra55317267Ctx) _ra55317267If2() {
	if __ractx._ra55317267Cond3() {
		__ractx._ra55317267Then4()
	}
}
func (__ractx *_ra55317267Ctx) _ra55317267Step5() {
	__ractx.v5 = make(map[string][]byte, len(__ractx.v3))
}
func (__ractx *_ra55317267Ctx) _ra55317267RangeValue7() {
	__ractx.t10 = __ractx.v3
}
func (__ractx *_ra55317267Ctx) _ra55317267Step9() {
	__ractx.v7, __ractx.v8 = __ractx.v0.ReadBytes(__ractx.v6)
}
func (__ractx *_ra55317267Ctx) _ra55317267Cond11() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra55317267Ctx) _ra55317267Then12() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_ra55317267Return)
	}
}
func (__ractx *_ra55317267Ctx) _ra55317267If10() {
	if __ractx._ra55317267Cond11() {
		__ractx._ra55317267Then12()
	}
}
func (__ractx *_ra55317267Ctx) _ra55317267Step13() {
	__ractx.v5[__ractx.v6] = __ractx.v7
}
func (__ractx *_ra55317267Ctx) _ra55317267Loop8() {
	__ractx._ra55317267Step9()
	__ractx._ra55317267If10()
	__ractx._ra55317267Step13()
}
func (__ractx *_ra55317267Ctx) _ra55317267Range6() {
	__ractx._ra55317267RangeValue7()
	for _, __ractx.v6 = range __ractx.t10 {
		if _ra55317267RunLoop(1, func() {
			__ractx._ra55317267Loop8()
		}) {
			return
		}
	}
}
