package modelserver

import (
	"net/http"

	"go.opentelemetry.io/otel/codes"
)

func (__ractx *_raa616f02bCtx) _raa616f02bIf6() {
	if __ractx._raa616f02bCond7() {
		__ractx._raa616f02bThen8()
	}
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep10() {
	__ractx.v9, __ractx.v10, __ractx.v11 = __ractx.v0.call(__ractx.v6, __ractx.v3, nil)
}
func (__ractx *_raa616f02bCtx) _raa616f02bCond12() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep14() {
	__ractx.v0.failChat(__ractx.v7, __ractx.v5, __ractx.v3.ID, __ractx.v11)
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep15() {
	writeServiceError(__ractx.v1, __ractx.v11)
}
func (__ractx *_raa616f02bCtx) _raa616f02bThen13() {
	__ractx._raa616f02bStep14()
	__ractx._raa616f02bStep15()
	{
		panic(_raa616f02bReturn)
	}
}
func (__ractx *_raa616f02bCtx) _raa616f02bIf11() {
	if __ractx._raa616f02bCond12() {
		__ractx._raa616f02bThen13()
	}
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep16() {
	__ractx.v7.SetStatus(codes.Ok, "")
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep17() {
	setChatResponseAttributes(__ractx.v7, __ractx.v9)
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep18() {
	__ractx.v0.publish(__ractx.v3, __ractx.v4, __ractx.v9, __ractx.v10, __ractx.v5)
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep19() {
	writeJSON(__ractx.v1, http.StatusOK, __ractx.v9)
}
func (__ractx *_raa616f02bCtx) execute() {
	__ractx._raa616f02bStep1()
	{
		deferFn := __ractx.v7.End
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raa616f02bIf2()
	__ractx._raa616f02bIf6()
	__ractx._raa616f02bStep10()
	__ractx._raa616f02bIf11()
	__ractx._raa616f02bStep16()
	__ractx._raa616f02bStep17()
	__ractx._raa616f02bStep18()
	__ractx._raa616f02bStep19()
}

var _raa616f02bReturn = &struct{}{}

type _raa616f02bLoop struct {
	id        int
	breakLoop bool
}

func _raa616f02bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa616f02bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa616f02bReturn {
		panic(value)
	}
}
func _raa616f02bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa616f02bRecoverLoop(id, recover())
	}()
	fn()
	return
}
