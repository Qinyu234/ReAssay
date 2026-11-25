package world

import "testing"

func TestVerifyRejectsInverseRewrite(t *testing.T) {
	__ractx := &_raa415542dCtx{v0: t}
	defer func() {
		value := recover()
		_raa415542dRecoverReturn(value)
	}()
	defer func() {
		_raa415542dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa415542dCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     string
	v5     error
	v6     string
	v7     Pair
	v8     error
	v9     error
	v10    error
	v11    []Record
	v12    error
	defers []func()
	t14    []string
	t15    []string
}

func (__ractx *_raa415542dCtx) _raa415542dStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_raa415542dCtx) _raa415542dCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa415542dCtx) _raa415542dStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raa415542dCtx) _raa415542dThen4() {
	__ractx._raa415542dStep5()
}
func (__ractx *_raa415542dCtx) _raa415542dIf2() {
	if __ractx._raa415542dCond3() {
		__ractx._raa415542dThen4()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dRangeValue7() {
	__ractx.t14 = []string{"a.txt", "b.txt", "c.txt"}
}
func (__ractx *_raa415542dCtx) _raa415542dCond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa415542dCtx) _raa415542dIfInit11() {
	__ractx.v5 = __ractx.v1.WriteBytes(__ractx.v4, []byte("old-"+__ractx.v4+"\n"))
}
func (__ractx *_raa415542dCtx) _raa415542dStep13() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raa415542dCtx) _raa415542dThen12() {
	__ractx._raa415542dStep13()
}
func (__ractx *_raa415542dCtx) _raa415542dIf9() {
	__ractx._raa415542dIfInit11()
	if __ractx._raa415542dCond10() {
		__ractx._raa415542dThen12()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dLoop8() {
	__ractx._raa415542dIf9()
}
func (__ractx *_raa415542dCtx) _raa415542dRange6() {
	__ractx._raa415542dRangeValue7()
	for _, __ractx.v4 = range __ractx.t14 {
		if _raa415542dRunLoop(1, func() {
			__ractx._raa415542dLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_raa415542dCtx) _raa415542dRangeValue15() {
	__ractx.t15 = []string{"a.txt", "b.txt", "c.txt"}
}
func (__ractx *_raa415542dCtx) _raa415542dStep17() {
	__ractx.v7, __ractx.v8 = applyOpPair(__ractx.v1,
		Op{Kind: KindRedirect, Path: __ractx.v6, Content: []byte("new-" + __ractx.v6 + "\n")})
}
