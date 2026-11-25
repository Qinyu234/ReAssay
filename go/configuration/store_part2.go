package configuration

import (
	"bytes"
	"fmt"
)

func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf12() {
	__ractx._ra13a96e0fIfInit14()
	if __ractx._ra13a96e0fCond13() {
		__ractx._ra13a96e0fThen15()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen11() {
	__ractx._ra13a96e0fIf12()
	{
		__ractx.t1, __ractx.t2 = __ractx.v4, nil
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf9() {
	if __ractx._ra13a96e0fCond10() {
		__ractx._ra13a96e0fThen11()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond17() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen18() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: read store: %w", __ractx.v6)
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf16() {
	if __ractx._ra13a96e0fCond17() {
		__ractx._ra13a96e0fThen18()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond20() bool {
	return len(bytes.TrimSpace(__ractx.v5)) == 0
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIfInit24() {
	__ractx.v8 = __ractx.v4.persistLocked()
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen25() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf22() {
	__ractx._ra13a96e0fIfInit24()
	if __ractx._ra13a96e0fCond23() {
		__ractx._ra13a96e0fThen25()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen21() {
	__ractx._ra13a96e0fIf22()
	{
		__ractx.t1, __ractx.t2 = __ractx.v4, nil
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf19() {
	if __ractx._ra13a96e0fCond20() {
		__ractx._ra13a96e0fThen21()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fStep26() {
	__ractx.v9, __ractx.v6 = parseStore(__ractx.v5)
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond28() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen29() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v6
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf27() {
	if __ractx._ra13a96e0fCond28() {
		__ractx._ra13a96e0fThen29()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fStep30() {
	__ractx.v4.configurations = __ractx.v9
}
