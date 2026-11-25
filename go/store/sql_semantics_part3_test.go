package store

import "testing"

type _ra947fc8fcCtx struct {
	v0     *testing.T
	v1     *Store
	v2     int64
	v3     *Session
	v4     error
	v5     error
	v6     *Session
	v7     []Event
	defers []func()
}

func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep2() {
	__ractx.v2 = int64(1)<<53 + 1
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep3() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Resume("/w", "deepseek", "exact")
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcThen6() {
	__ractx._ra947fc8fcStep7()
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcIf4() {
	if __ractx._ra947fc8fcCond5() {
		__ractx._ra947fc8fcThen6()
	}
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcIfInit10() {
	__ractx.v5 = __ractx.v3.Append(Event{Type: "message", Role: "assistant", Time: __ractx.v2, Output: 3})
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep12() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcThen11() {
	__ractx._ra947fc8fcStep12()
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcIf8() {
	__ractx._ra947fc8fcIfInit10()
	if __ractx._ra947fc8fcCond9() {
		__ractx._ra947fc8fcThen11()
	}
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep13() {
	__ractx.v6, __ractx.v4 = __ractx.v1.Load(__ractx.v3.ID())
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcCond15() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep17() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcThen16() {
	__ractx._ra947fc8fcStep17()
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcIf14() {
	if __ractx._ra947fc8fcCond15() {
		__ractx._ra947fc8fcThen16()
	}
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep18() {
	__ractx.v7 = __ractx.v6.Messages()
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcCond20() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcStep22() {
	__ractx.v0.Fatalf("read %d events", len(__ractx.v7))
}
func (__ractx *_ra947fc8fcCtx) _ra947fc8fcThen21() {
	__ractx._ra947fc8fcStep22()
}
