package world

import "crypto/sha256"

func (o Op) inverseRemove(w *World) (Op, error) {
	if o.Kind == KindRmUndo {
		return Op{Kind: KindRm, Path: o.Path}, nil
	}
	content, err := w.ReadBytes(o.Path)
	if err != nil {
		return Op{}, err
	}
	sum := sha256.Sum256(content)
	return Op{Kind: KindRmUndo, Path: o.Path, Pre: sum[:]}, nil
}
func priorOrDelete(w *World, path string) (result1 Op, result2 error) {
	__ractx := &_ra3259e0c6Ctx{v0: w, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra3259e0c6RecoverReturn(value)
	}()
	defer func() {
		_ra3259e0c6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3259e0c6Ctx struct {
	v0     *World
	v1     string
	t2     Op
	t3     error
	v4     bool
	v5     error
	v6     []byte
	defers []func()
}

func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Step1() {
	__ractx.v4, __ractx.v5 = __ractx.v0.ExistsFile(__ractx.v1)
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Then4() {
	{
		__ractx.t2, __ractx.t3 = Op{}, __ractx.v5
		panic(_ra3259e0c6Return)
	}
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6If2() {
	if __ractx._ra3259e0c6Cond3() {
		__ractx._ra3259e0c6Then4()
	}
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Cond6() bool {
	return !__ractx.v4
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Then7() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindUnlink, Path: __ractx.v1}, nil
		panic(_ra3259e0c6Return)
	}
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6If5() {
	if __ractx._ra3259e0c6Cond6() {
		__ractx._ra3259e0c6Then7()
	}
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Step8() {
	__ractx.v6, __ractx.v5 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6Then11() {
	{
		__ractx.t2, __ractx.t3 = Op{}, __ractx.v5
		panic(_ra3259e0c6Return)
	}
}
func (__ractx *_ra3259e0c6Ctx) _ra3259e0c6If9() {
	if __ractx._ra3259e0c6Cond10() {
		__ractx._ra3259e0c6Then11()
	}
}
func (__ractx *_ra3259e0c6Ctx) execute() {
	__ractx._ra3259e0c6Step1()
	__ractx._ra3259e0c6If2()
	__ractx._ra3259e0c6If5()
	__ractx._ra3259e0c6Step8()
	__ractx._ra3259e0c6If9()
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindRedirect, Path: __ractx.v1, Content: __ractx.v6}, nil
		panic(_ra3259e0c6Return)
	}
}
