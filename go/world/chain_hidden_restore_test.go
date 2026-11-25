package world

import "testing"

func TestRmUndoRestoresMatchingPreImage(t *testing.T) {
	__ractx := &_ra66d80155Ctx{v0: t}
	defer func() {
		value := recover()
		_ra66d80155RecoverReturn(value)
	}()
	defer func() {
		_ra66d80155RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra66d80155Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     Pair
	v6     error
	v7     error
	v8     string
	v9     error
	defers []func()
}

func (__ractx *_ra66d80155Ctx) _ra66d80155Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then4() {
	__ractx._ra66d80155Step5()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If2() {
	if __ractx._ra66d80155Cond3() {
		__ractx._ra66d80155Then4()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155IfInit8() {
	__ractx.v4 = __ractx.v1.WriteBytes("a.txt", []byte("original\n"))
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step10() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then9() {
	__ractx._ra66d80155Step10()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If6() {
	__ractx._ra66d80155IfInit8()
	if __ractx._ra66d80155Cond7() {
		__ractx._ra66d80155Then9()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step11() {
	__ractx.v5, __ractx.v3 = applyOpPair(__ractx.v1, Op{Kind: KindRm, Path: "a.txt"})
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Step15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Then14() {
	__ractx._ra66d80155Step15()
}
func (__ractx *_ra66d80155Ctx) _ra66d80155If12() {
	if __ractx._ra66d80155Cond13() {
		__ractx._ra66d80155Then14()
	}
}
func (__ractx *_ra66d80155Ctx) _ra66d80155Cond17() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra66d80155Ctx) _ra66d80155IfInit18() {
	_, __ractx.v6 = __ractx.v2.Append("rm a.txt", []Pair{__ractx.v5})
}
