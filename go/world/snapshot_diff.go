package world

type Diff struct {
	Added   []string
	Changed []string
	Removed []string
}

func Compare(before, after *Snapshot) (result1 Diff) {
	__ractx := &_rac3861f8fCtx{v0: before, v1: after}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rac3861f8fRecoverReturn(value)
	}()
	defer func() {
		_rac3861f8fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac3861f8fCtx struct {
	v0     *Snapshot
	v1     *Snapshot
	t2     Diff
	v3     Diff
	v4     string
	v5     string
	v6     string
	v7     bool
	v8     string
	v9     bool
	defers []func()
	t11    map[string]string
	t12    map[string]string
}

func (__ractx *_rac3861f8fCtx) _rac3861f8fRangeValue2() {
	__ractx.t11 = __ractx.v1.Files
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fStep4() {
	__ractx.v6, __ractx.v7 = __ractx.v0.Files[__ractx.v4]
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCase6() bool {
	return !__ractx.v7
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fStep8() {
	__ractx.v3.Added = append(__ractx.v3.Added, __ractx.v4)
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCaseBody7() {
	__ractx._rac3861f8fStep8()
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCase9() bool {
	return __ractx.v6 != __ractx.v5
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fStep11() {
	__ractx.v3.Changed = append(__ractx.v3.Changed, __ractx.v4)
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCaseBody10() {
	__ractx._rac3861f8fStep11()
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fSwitchEnd12() {
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCase13() {
	if __ractx._rac3861f8fCase9() {
		__ractx._rac3861f8fCaseBody10()
		return
	} else {
		__ractx._rac3861f8fSwitchEnd12()
	}
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fCase14() {
	if __ractx._rac3861f8fCase6() {
		__ractx._rac3861f8fCaseBody7()
		return
	} else {
		__ractx._rac3861f8fCase13()
	}
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fSwitch5() {
	__ractx._rac3861f8fCase14()
}
func (__ractx *_rac3861f8fCtx) _rac3861f8fLoop3() {
	__ractx._rac3861f8fStep4()
	__ractx._rac3861f8fSwitch5()
}
