package telemetry

import (
	"context"
	"os"
)

func (r *Recorder) Close() (result1 error) {
	__ractx := &_ra95afc8ecCtx{v0: r}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra95afc8ecRecoverReturn(value)
	}()
	defer func() {
		_ra95afc8ecRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra95afc8ecCtx struct {
	v0     *Recorder
	t1     error
	v2     context.Context
	v3     context.CancelFunc
	v4     error
	v5     *os.File
	v6     error
	defers []func()
}

func (__ractx *_ra95afc8ecCtx) _ra95afc8ecCond2() bool {
	return __ractx.v0 == nil || __ractx.v0.provider == nil
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecThen3() {
	{
		__ractx.t1 = nil
		panic(_ra95afc8ecReturn)
	}
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecIf1() {
	if __ractx._ra95afc8ecCond2() {
		__ractx._ra95afc8ecThen3()
	}
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecStep4() {
	__ractx.v2, __ractx.v3 = context.WithTimeout(context.Background(), closeTimeout)
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecStep5() {
	__ractx.v4 = __ractx.v0.provider.Shutdown(__ractx.v2)
	__ractx.v0.mu.Lock()
	__ractx.v5 = __ractx.v0.file
	__ractx.v0.file = nil
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecStep6() {
	__ractx.v0.mu.Unlock()
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecCond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecStep10() {
	__ractx.v6 = __ractx.v5.Close()
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecThen9() {
	__ractx._ra95afc8ecStep10()
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecIf7() {
	if __ractx._ra95afc8ecCond8() {
		__ractx._ra95afc8ecThen9()
	}
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecCond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecStep14() {
	__ractx.v0.recordRemoteError(__ractx.v4)
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecThen13() {
	__ractx._ra95afc8ecStep14()
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecIf11() {
	if __ractx._ra95afc8ecCond12() {
		__ractx._ra95afc8ecThen13()
	}
}
func (__ractx *_ra95afc8ecCtx) _ra95afc8ecCond16() bool {
	return __ractx.v6 != nil
}
