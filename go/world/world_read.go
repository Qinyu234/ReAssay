package world

import "os"

func (w *World) Read(relative string) (string, error) {
	bytes, err := w.ReadBytes(relative)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
func (w *World) ReadBytes(relative string) (result1 []byte, result2 error) {
	__ractx := &_ra198a249bCtx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra198a249bRecoverReturn(value)
	}()
	defer func() {
		_ra198a249bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra198a249bCtx struct {
	v0     *World
	v1     string
	t2     []byte
	t3     error
	v4     string
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_ra198a249bCtx) _ra198a249bCond2() bool {
	return __ractx.v0.IsHidden(__ractx.v1)
}
func (__ractx *_ra198a249bCtx) _ra198a249bThen3() {
	{
		__ractx.t2, __ractx.t3 = nil, ErrNotVisible
		panic(_ra198a249bReturn)
	}
}
func (__ractx *_ra198a249bCtx) _ra198a249bIf1() {
	if __ractx._ra198a249bCond2() {
		__ractx._ra198a249bThen3()
	}
}
func (__ractx *_ra198a249bCtx) _ra198a249bStep4() {
	__ractx.v4, __ractx.v5 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_ra198a249bCtx) _ra198a249bCond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra198a249bCtx) _ra198a249bThen7() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra198a249bReturn)
	}
}
func (__ractx *_ra198a249bCtx) _ra198a249bIf5() {
	if __ractx._ra198a249bCond6() {
		__ractx._ra198a249bThen7()
	}
}
func (__ractx *_ra198a249bCtx) _ra198a249bCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra198a249bCtx) _ra198a249bIfInit10() {
	__ractx.v6 = checkRegular(__ractx.v4)
}
func (__ractx *_ra198a249bCtx) _ra198a249bThen11() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v6
		panic(_ra198a249bReturn)
	}
}
func (__ractx *_ra198a249bCtx) _ra198a249bIf8() {
	__ractx._ra198a249bIfInit10()
	if __ractx._ra198a249bCond9() {
		__ractx._ra198a249bThen11()
	}
}
func (__ractx *_ra198a249bCtx) execute() {
	__ractx._ra198a249bIf1()
	__ractx._ra198a249bStep4()
	__ractx._ra198a249bIf5()
	__ractx._ra198a249bIf8()
	{
		__ractx.t2, __ractx.t3 = os.ReadFile(__ractx.v4)
		panic(_ra198a249bReturn)
	}
}

var _ra198a249bReturn = &struct{}{}
