package hlc

import (
	"errors"
	"time"
)

func New(node, path string) (*Clock, error) {
	return NewWithOptions(node, path, Options{})
}
func NewWithOptions(node, path string, opts Options) (result1 *Clock, result2 error) {
	__ractx := &_ra43d2760aCtx{v0: node, v1: path, v2: opts}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra43d2760aRecoverReturn(value)
	}()
	defer func() {
		_ra43d2760aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra43d2760aCtx struct {
	v0     string
	v1     string
	v2     Options
	t3     *Clock
	t4     error
	v5     int64
	v6     *Clock
	v7     []byte
	v8     error
	v9     diskState
	v10    error
	defers []func()
}

func (__ractx *_ra43d2760aCtx) _ra43d2760aCond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aThen3() {
	{
		__ractx.t3, __ractx.t4 = nil, errors.New("hlc: node must not be empty")
		panic(_ra43d2760aReturn)
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIf1() {
	if __ractx._ra43d2760aCond2() {
		__ractx._ra43d2760aThen3()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep4() {
	__ractx.v5 = int64(DefaultMaxRemoteAhead / time.Millisecond)
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCase6() bool {
	return __ractx.v2.MaxRemoteAhead > 0
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep8() {
	__ractx.v5 = __ractx.v2.MaxRemoteAhead.Milliseconds()
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCaseBody7() {
	__ractx._ra43d2760aStep8()
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCase9() bool {
	return __ractx.v2.MaxRemoteAhead < 0
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep11() {
	__ractx.v5 = -1
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCaseBody10() {
	__ractx._ra43d2760aStep11()
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aSwitchEnd12() {
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCase13() {
	if __ractx._ra43d2760aCase9() {
		__ractx._ra43d2760aCaseBody10()
		return
	} else {
		__ractx._ra43d2760aSwitchEnd12()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCase14() {
	if __ractx._ra43d2760aCase6() {
		__ractx._ra43d2760aCaseBody7()
		return
	} else {
		__ractx._ra43d2760aCase13()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aSwitch5() {
	__ractx._ra43d2760aCase14()
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep15() {
	__ractx.v6 = &Clock{node: __ractx.v0, path: __ractx.v1, now: time.Now, maxRemoteAhead: __ractx.v5}
}
