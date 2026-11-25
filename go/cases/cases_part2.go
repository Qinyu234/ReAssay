package cases

import (
	"fmt"
	"path/filepath"
)

func (__ractx *_ra608bed2dCtx) _ra608bed2dThen13() {
	__ractx._ra608bed2dIf14()
	{
		__ractx.t1, __ractx.t2 = Plan{}, fmt.Errorf("%s: decode case.json: %w", __ractx.v0, __ractx.v9)
		panic(_ra608bed2dReturn)
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIf10() {
	__ractx._ra608bed2dIfInit12()
	if __ractx._ra608bed2dCond11() {
		__ractx._ra608bed2dThen13()
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dCond19() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIfInit20() {
	__ractx.v10 = __ractx.v5.Validate()
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dThen21() {
	{
		__ractx.t1, __ractx.t2 = Plan{}, fmt.Errorf("%s: %w", __ractx.v0, __ractx.v10)
		panic(_ra608bed2dReturn)
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIf18() {
	__ractx._ra608bed2dIfInit20()
	if __ractx._ra608bed2dCond19() {
		__ractx._ra608bed2dThen21()
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dCond23() bool {
	return filepath.Base(__ractx.v0) != __ractx.v5.ID
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dThen24() {
	{
		__ractx.t1, __ractx.t2 = Plan{}, fmt.Errorf("%s: directory name does not match id %q", __ractx.v0, __ractx.v5.ID)
		panic(_ra608bed2dReturn)
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIf22() {
	if __ractx._ra608bed2dCond23() {
		__ractx._ra608bed2dThen24()
	}
}
func (__ractx *_ra608bed2dCtx) execute() {
	__ractx._ra608bed2dStep1()
	__ractx._ra608bed2dIf2()
	{
		__ractx.v5 = *new(Plan)
	}
	__ractx._ra608bed2dStep5()
	__ractx._ra608bed2dIf6()
	{
		__ractx.v8 = *new(any)
	}
	__ractx._ra608bed2dIf10()
	__ractx._ra608bed2dIf18()
	__ractx._ra608bed2dIf22()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra608bed2dReturn)
	}
}

var _ra608bed2dReturn = &struct{}{}

type _ra608bed2dLoop struct {
	id        int
	breakLoop bool
}

func _ra608bed2dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra608bed2dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra608bed2dReturn {
		panic(value)
	}
}
func _ra608bed2dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra608bed2dRecoverLoop(id, recover())
	}()
	fn()
	return
}
