package modelserver

import "fmt"

func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eCond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eThen7() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("modelserver: read usage ledger: %w", __ractx.v5)
		panic(_ra8a4ccd8eReturn)
	}
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eIf5() {
	if __ractx._ra8a4ccd8eCond6() {
		__ractx._ra8a4ccd8eThen7()
	}
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eStep8() {
	__ractx.v6, __ractx.v5 = decodeLedger(string(__ractx.v4))
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eCond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eThen11() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra8a4ccd8eReturn)
	}
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eIf9() {
	if __ractx._ra8a4ccd8eCond10() {
		__ractx._ra8a4ccd8eThen11()
	}
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eCond13() bool {
	return len(__ractx.v6) > __ractx.v1
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eStep15() {
	__ractx.v6 = __ractx.v6[len(__ractx.v6)-__ractx.v1:]
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eThen14() {
	__ractx._ra8a4ccd8eStep15()
}
func (__ractx *_ra8a4ccd8eCtx) _ra8a4ccd8eIf12() {
	if __ractx._ra8a4ccd8eCond13() {
		__ractx._ra8a4ccd8eThen14()
	}
}
func (__ractx *_ra8a4ccd8eCtx) execute() {
	__ractx._ra8a4ccd8eStep1()
	__ractx._ra8a4ccd8eIf2()
	__ractx._ra8a4ccd8eIf5()
	__ractx._ra8a4ccd8eStep8()
	__ractx._ra8a4ccd8eIf9()
	__ractx._ra8a4ccd8eIf12()
	{
		__ractx.t2, __ractx.t3 = __ractx.v6, nil
		panic(_ra8a4ccd8eReturn)
	}
}

var _ra8a4ccd8eReturn = &struct{}{}

type _ra8a4ccd8eLoop struct {
	id        int
	breakLoop bool
}

func _ra8a4ccd8eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8a4ccd8eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8a4ccd8eReturn {
		panic(value)
	}
}
func _ra8a4ccd8eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8a4ccd8eRecoverLoop(id, recover())
	}()
	fn()
	return
}
