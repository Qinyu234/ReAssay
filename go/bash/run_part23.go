package bash

import (
	"reassay/world"
	"strings"
)

func lsStep(w *world.World, dir string) (string, []world.Pair, error) {
	entries, err := w.ListDir(dir)
	if err != nil {
		return "", nil, err
	}
	if len(entries) == 0 {
		return "", nil, nil
	}
	return strings.Join(entries, "\n") + "\n", nil, nil
}
func grepStep(w *world.World, needle, glob string,
	opts grepOpts) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_rae17e759fCtx{v0: w, v1: needle, v2: glob, v3: opts}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		result3 = __ractx.t6
		_rae17e759fRecoverReturn(value)
	}()
	defer func() {
		_rae17e759fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae17e759fCtx struct {
	v0     *world.World
	v1     string
	v2     string
	v3     grepOpts
	t4     string
	t5     []world.Pair
	t6     error
	v7     []string
	v8     error
	v9     []string
	v10    string
	v11    []byte
	v12    error
	v13    int
	v14    string
	defers []func()
	t16    []string
	t17    []string
}

func (__ractx *_rae17e759fCtx) _rae17e759fStep1() {
	__ractx.v7, __ractx.v8 = __ractx.v0.List()
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rae17e759fCtx) _rae17e759fThen4() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v8
		panic(_rae17e759fReturn)
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf2() {
	if __ractx._rae17e759fCond3() {
		__ractx._rae17e759fThen4()
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fRangeValue6() {
	__ractx.t16 = __ractx.v7
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond9() bool {
	return __ractx.v2 != "" && !globMatch(__ractx.v2, __ractx.v10)
}
func (__ractx *_rae17e759fCtx) _rae17e759fThen10() {
	panic(_rae17e759fLoop{id: 1, breakLoop: false})
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf8() {
	if __ractx._rae17e759fCond9() {
		__ractx._rae17e759fThen10()
	}
}
func (__ractx *_rae17e759fCtx) _rae17e759fStep11() {
	__ractx.v11, __ractx.v12 = __ractx.v0.ReadBytes(__ractx.v10)
}
func (__ractx *_rae17e759fCtx) _rae17e759fCond13() bool {
	return __ractx.v12 != nil
}
func (__ractx *_rae17e759fCtx) _rae17e759fThen14() {
	panic(_rae17e759fLoop{id: 1, breakLoop: false})
}
func (__ractx *_rae17e759fCtx) _rae17e759fIf12() {
	if __ractx._rae17e759fCond13() {
		__ractx._rae17e759fThen14()
	}
}
