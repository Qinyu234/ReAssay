package world

import "fmt"

func (o Op) applySplice(w *World) (result1 error) {
	__ractx := &_ra243ca226Ctx{v0: o, v1: w}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra243ca226RecoverReturn(value)
	}()
	defer func() {
		_ra243ca226RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra243ca226Ctx struct {
	v0     Op
	v1     *World
	t2     error
	v3     []byte
	v4     error
	v5     []byte
	defers []func()
	t7     Kind
}

func (__ractx *_ra243ca226Ctx) _ra243ca226Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v1.ReadBytes(__ractx.v0.Path)
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Then4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra243ca226Return)
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226If2() {
	if __ractx._ra243ca226Cond3() {
		__ractx._ra243ca226Then4()
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Case6() bool {
	return __ractx.t7 == KindSplice
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Step8() {
	__ractx.v5, __ractx.v4 = spliceBytes(__ractx.v3, __ractx.v0.Off, __ractx.v0.Drop, __ractx.v0.Content)
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Cond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Then11() {
	{
		__ractx.t2 = fmt.Errorf("splice %s: %w", __ractx.v0.Path, __ractx.v4)
		panic(_ra243ca226Return)
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226If9() {
	if __ractx._ra243ca226Cond10() {
		__ractx._ra243ca226Then11()
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226CaseBody7() {
	__ractx._ra243ca226Step8()
	__ractx._ra243ca226If9()
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Case12() bool {
	return __ractx.t7 == KindSpliceRestore
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Step14() {
	__ractx.v5, __ractx.v4 = restoreSplice(__ractx.v3, __ractx.v0.Pre, __ractx.v0.Post, __ractx.v0.Off, __ractx.v0.Hint)
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Cond16() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Then17() {
	{
		__ractx.t2 = fmt.Errorf("splice_restore %s: %w", __ractx.v0.Path, __ractx.v4)
		panic(_ra243ca226Return)
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226If15() {
	if __ractx._ra243ca226Cond16() {
		__ractx._ra243ca226Then17()
	}
}
