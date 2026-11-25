package modelserver

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type ledger struct {
	path string
	mu   sync.Mutex
}

func (l *ledger) append(line UsageLine) (result1 error) {
	__ractx := &_ra9993b8bdCtx{v0: l, v1: line}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra9993b8bdRecoverReturn(value)
	}()
	defer func() {
		_ra9993b8bdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9993b8bdCtx struct {
	v0     *ledger
	v1     UsageLine
	t2     error
	v3     []byte
	v4     error
	v5     *os.File
	v6     error
	defers []func()
}

func (__ractx *_ra9993b8bdCtx) _ra9993b8bdStep1() {
	__ractx.v3, __ractx.v4 = json.Marshal(__ractx.v1)
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdThen4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra9993b8bdReturn)
	}
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdIf2() {
	if __ractx._ra9993b8bdCond3() {
		__ractx._ra9993b8bdThen4()
	}
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdStep5() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdStep6() {
	__ractx.v5, __ractx.v4 = os.OpenFile(__ractx.v0.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdCond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdThen9() {
	{
		__ractx.t2 = fmt.Errorf("modelserver: open usage ledger: %w", __ractx.v4)
		panic(_ra9993b8bdReturn)
	}
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdIf7() {
	if __ractx._ra9993b8bdCond8() {
		__ractx._ra9993b8bdThen9()
	}
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdCond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdIfInit12() {
	_, __ractx.v6 = __ractx.v5.Write(append(__ractx.v3, '\n'))
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdThen13() {
	{
		__ractx.t2 = fmt.Errorf("modelserver: write usage ledger: %w", __ractx.v6)
		panic(_ra9993b8bdReturn)
	}
}
func (__ractx *_ra9993b8bdCtx) _ra9993b8bdIf10() {
	__ractx._ra9993b8bdIfInit12()
	if __ractx._ra9993b8bdCond11() {
		__ractx._ra9993b8bdThen13()
	}
}
