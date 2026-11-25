package modelserver_test

import "net/http"

func (__ractx *_ra998c7fffCtx) _ra998c7fffStep2() {
	__ractx.v4, __ractx.v5, __ractx.v6 = __ractx.v0.recordHit(__ractx.v3, __ractx.v2)
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffCond4() bool {
	return !waitForVendor(__ractx.v2, __ractx.v5)
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffThen5() {
	{
		panic(_ra998c7fffReturn)
	}
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffIf3() {
	if __ractx._ra998c7fffCond4() {
		__ractx._ra998c7fffThen5()
	}
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffCond7() bool {
	return __ractx.v6
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffStep9() {
	http.Error(__ractx.v1, `{"error":{"message":"temporary vendor failure"}}`, http.StatusInternalServerError)
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffThen8() {
	__ractx._ra998c7fffStep9()
	{
		panic(_ra998c7fffReturn)
	}
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffIf6() {
	if __ractx._ra998c7fffCond7() {
		__ractx._ra998c7fffThen8()
	}
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffStep10() {
	__ractx.v7, __ractx.v8 = __ractx.v0.snapshot()
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffCond12() bool {
	return __ractx.v3.Stream
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffStep14() {
	writeVendorStream(__ractx.v1, __ractx.v7, __ractx.v8)
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffThen13() {
	__ractx._ra998c7fffStep14()
	{
		panic(_ra998c7fffReturn)
	}
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffIf11() {
	if __ractx._ra998c7fffCond12() {
		__ractx._ra998c7fffThen13()
	}
}
func (__ractx *_ra998c7fffCtx) _ra998c7fffStep15() {
	writeVendorJSON(__ractx.v1, __ractx.v7, __ractx.v8)
}
func (__ractx *_ra998c7fffCtx) execute() {
	__ractx._ra998c7fffStep1()
	__ractx._ra998c7fffStep2()
	{
		deferFn := __ractx.v0.finishHit
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra998c7fffIf3()
	__ractx._ra998c7fffIf6()
	__ractx._ra998c7fffStep10()
	__ractx._ra998c7fffIf11()
	__ractx._ra998c7fffStep15()
}

var _ra998c7fffReturn = &struct{}{}

type _ra998c7fffLoop struct {
	id        int
	breakLoop bool
}

func _ra998c7fffRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
