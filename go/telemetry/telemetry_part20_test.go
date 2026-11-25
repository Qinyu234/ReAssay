package telemetry

import (
	"context"
	"net/http"
)

func (__ractx *_raa31978eCtx) _raa31978eCond8() bool {
	return __ractx.v3 == nil
}
func (__ractx *_raa31978eCtx) _raa31978eStep10() {
	__ractx.v0.Fatalf("From returned nil")
}
func (__ractx *_raa31978eCtx) _raa31978eThen9() {
	__ractx._raa31978eStep10()
}
func (__ractx *_raa31978eCtx) _raa31978eIf7() {
	if __ractx._raa31978eCond8() {
		__ractx._raa31978eThen9()
	}
}
func (__ractx *_raa31978eCtx) _raa31978eStep11() {
	__ractx.v4 = http.Header{}
}
func (__ractx *_raa31978eCtx) _raa31978eStep12() {
	__ractx.v3.Inject(context.Background(), __ractx.v4)
}
func (__ractx *_raa31978eCtx) _raa31978eCond14() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_raa31978eCtx) _raa31978eStep16() {
	__ractx.v0.Fatalf("writing header from an empty context: %v", __ractx.v4)
}
func (__ractx *_raa31978eCtx) _raa31978eThen15() {
	__ractx._raa31978eStep16()
}
func (__ractx *_raa31978eCtx) _raa31978eIf13() {
	if __ractx._raa31978eCond14() {
		__ractx._raa31978eThen15()
	}
}
func (__ractx *_raa31978eCtx) _raa31978eStep17() {
	__ractx.v5.Inject(context.Background(), __ractx.v4)
}
func (__ractx *_raa31978eCtx) _raa31978eStep18() {
	__ractx.v3.Inject(context.Background(), nil)
}
func (__ractx *_raa31978eCtx) _raa31978eStep19() {
	__ractx.v3.Inject(nil, __ractx.v4)
}
func (__ractx *_raa31978eCtx) execute() {
	__ractx._raa31978eStep1()
	__ractx._raa31978eIf2()
	__ractx._raa31978eStep6()
	__ractx._raa31978eIf7()
	__ractx._raa31978eStep11()
	__ractx._raa31978eStep12()
	__ractx._raa31978eIf13()
	{
		__ractx.v5 = *new(*Recorder)
	}
	__ractx._raa31978eStep17()
	__ractx._raa31978eStep18()
	__ractx._raa31978eStep19()
}

var _raa31978eReturn = &struct{}{}

type _raa31978eLoop struct {
	id        int
	breakLoop bool
}

func _raa31978eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa31978eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa31978eReturn {
		panic(value)
	}
}
func _raa31978eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa31978eRecoverLoop(id, recover())
	}()
	fn()
	return
}
