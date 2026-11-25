package world

import "testing"

func TestMergeExternalIsDeterministic(t *testing.T) {
	__ractx := &_rab1119f8bCtx{v0: t}
	defer func() {
		value := recover()
		_rab1119f8bRecoverReturn(value)
	}()
	defer func() {
		_rab1119f8bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab1119f8bCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     string
	v4     error
	v5     *Snapshot
	v6     error
	v7     error
	v8     error
	v9     error
	v10    error
	v11    error
	v12    *Snapshot
	v13    []Pair
	v14    []Pair
	defers []func()
	t16    map[string]string
}

func (__ractx *_rab1119f8bCtx) _rab1119f8bStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bRangeValue3() {
	__ractx.t16 = map[string]string{"old1.txt": "one\n", "old2.txt": "two\n", "edit.txt": "before\n", "z.txt": "gone\n"}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIfInit7() {
	__ractx.v4 = __ractx.v1.WriteBytes(__ractx.v2, []byte(__ractx.v3))
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep9() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bThen8() {
	__ractx._rab1119f8bStep9()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIf5() {
	__ractx._rab1119f8bIfInit7()
	if __ractx._rab1119f8bCond6() {
		__ractx._rab1119f8bThen8()
	}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bLoop4() {
	__ractx._rab1119f8bIf5()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bRange2() {
	__ractx._rab1119f8bRangeValue3()
	for __ractx.v2, __ractx.v3 = range __ractx.t16 {
		if _rab1119f8bRunLoop(1, func() {
			__ractx._rab1119f8bLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep10() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Capture()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bCond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep14() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bThen13() {
	__ractx._rab1119f8bStep14()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIf11() {
	if __ractx._rab1119f8bCond12() {
		__ractx._rab1119f8bThen13()
	}
}
