package world

import (
	"path/filepath"
	"strings"
)

func (w *World) resolve(relative string, createParents bool) (result1 string, result2 error) {
	__ractx := &_rab308d8dCtx{v0: w, v1: relative, v2: createParents}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rab308d8dRecoverReturn(value)
	}()
	defer func() {
		_rab308d8dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab308d8dCtx struct {
	v0     *World
	v1     string
	v2     bool
	t3     string
	t4     error
	v5     []string
	v6     string
	v7     string
	v8     int
	v9     string
	v10    bool
	v11    string
	v12    bool
	v13    error
	defers []func()
	t15    []string
	t16    []string
}

func (__ractx *_rab308d8dCtx) _rab308d8dCond2() bool {
	return _raAny(func() bool {
		return __ractx.v1 == ""
	}, func() bool {
		return filepath.IsAbs(__ractx.v1)
	}, func() bool {
		return hasVolume(__ractx.v1)
	}, func() bool {
		return strings.HasPrefix(__ractx.v1, "/")
	}, func() bool {
		return strings.HasPrefix(__ractx.v1, `\`)
	})
}
func (__ractx *_rab308d8dCtx) _rab308d8dThen3() {
	{
		__ractx.t3, __ractx.t4 = "", ErrInvalidPath
		panic(_rab308d8dReturn)
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dIf1() {
	if __ractx._rab308d8dCond2() {
		__ractx._rab308d8dThen3()
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dStep4() {
	__ractx.v5 = strings.Split(__ractx.v1, "/")
}
func (__ractx *_rab308d8dCtx) _rab308d8dRangeValue6() {
	__ractx.t15 = __ractx.v5
}
func (__ractx *_rab308d8dCtx) _rab308d8dCond9() bool {
	return !validSegment(__ractx.v6)
}
func (__ractx *_rab308d8dCtx) _rab308d8dThen10() {
	{
		__ractx.t3, __ractx.t4 = "", ErrInvalidPath
		panic(_rab308d8dReturn)
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dIf8() {
	if __ractx._rab308d8dCond9() {
		__ractx._rab308d8dThen10()
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dLoop7() {
	__ractx._rab308d8dIf8()
}
func (__ractx *_rab308d8dCtx) _rab308d8dRange5() {
	__ractx._rab308d8dRangeValue6()
	for _, __ractx.v6 = range __ractx.t15 {
		if _rab308d8dRunLoop(1, func() {
			__ractx._rab308d8dLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dStep11() {
	__ractx.v7 = __ractx.v0.root
}
func (__ractx *_rab308d8dCtx) _rab308d8dRangeValue13() {
	__ractx.t16 = __ractx.v5
}
func (__ractx *_rab308d8dCtx) _rab308d8dStep15() {
	__ractx.v10 = __ractx.v8 == len(__ractx.v5)-1
	__ractx.v11, __ractx.v12, __ractx.v13 = __ractx.v0.resolvePart(__ractx.v7, __ractx.v9, __ractx.v10, __ractx.v2)
}
