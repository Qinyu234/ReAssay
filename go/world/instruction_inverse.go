package world

func (o Op) Inverse(w *World) (result1 Op, result2 error) {
	__ractx := &_ra9fb6c476Ctx{v0: o, v1: w}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra9fb6c476RecoverReturn(value)
	}()
	defer func() {
		_ra9fb6c476RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9fb6c476Ctx struct {
	v0     Op
	v1     *World
	t2     Op
	t3     error
	v4     string
	v5     []byte
	v6     error
	defers []func()
	t8     Kind
}

func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case2() bool {
	return _ra9fb6c476Any(func() bool {
		return __ractx.t8 == KindRedirect
	}, func() bool {
		return __ractx.t8 == KindCp
	})
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Step4() {
	__ractx.v4 = __ractx.v0.Path
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Cond6() bool {
	return __ractx.v0.Kind == KindCp
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Step8() {
	__ractx.v4 = __ractx.v0.Dst
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Then7() {
	__ractx._ra9fb6c476Step8()
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476If5() {
	if __ractx._ra9fb6c476Cond6() {
		__ractx._ra9fb6c476Then7()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody3() {
	__ractx._ra9fb6c476Step4()
	__ractx._ra9fb6c476If5()
	{
		__ractx.t2, __ractx.t3 = priorOrDelete(__ractx.v1, __ractx.v4)
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case9() bool {
	return __ractx.t8 == KindRedirectAppend
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Step11() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ReadBytes(__ractx.v0.Path)
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Then14() {
	{
		__ractx.t2, __ractx.t3 = Op{}, __ractx.v6
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476If12() {
	if __ractx._ra9fb6c476Cond13() {
		__ractx._ra9fb6c476Then14()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody10() {
	__ractx._ra9fb6c476Step11()
	__ractx._ra9fb6c476If12()
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindRedirect, Path: __ractx.v0.Path, Content: __ractx.v5}, nil
		panic(_ra9fb6c476Return)
	}
}
