package bash

import (
	"errors"
	"reassay/world"
)

func (__ractx *_ra14adc20aCtx) _ra14adc20aThen57() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, 1, nil, __ractx.v11
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf55() {
	if __ractx._ra14adc20aCond56() {
		__ractx._ra14adc20aThen57()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep58() {
	__ractx.v29, __ractx.v11 = __ractx.v1.MergeExternal(__ractx.v12, __ractx.v28)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond60() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen61() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, 1, nil, __ractx.v11
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf59() {
	if __ractx._ra14adc20aCond60() {
		__ractx._ra14adc20aThen61()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond63() bool {
	return __ractx.v18
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep65() {
	__ractx.v30 = observeResources(__ractx.v0, __ractx.v17, __ractx.v19)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aRangeValue67() {
	__ractx.t36 = effectFor(__ractx.v4[0], __ractx.v4, __ractx.v2, __ractx.v20, __ractx.v30)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond70() bool {
	return __ractx.v33 == nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIfInit71() {
	__ractx.v32, __ractx.v33 = world.EffectPair(__ractx.v31)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep73() {
	__ractx.v29 = append(__ractx.v29, __ractx.v32)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen72() {
	__ractx._ra14adc20aStep73()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf69() {
	__ractx._ra14adc20aIfInit71()
	if __ractx._ra14adc20aCond70() {
		__ractx._ra14adc20aThen72()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aLoop68() {
	__ractx._ra14adc20aIf69()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aRange66() {
	__ractx._ra14adc20aRangeValue67()
	for _, __ractx.v31 = range __ractx.t36 {
		if _ra14adc20aRunLoop(1, func() {
			__ractx._ra14adc20aLoop68()
		}) {
			return
		}
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen64() {
	__ractx._ra14adc20aStep65()
	__ractx._ra14adc20aRange66()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf62() {
	if __ractx._ra14adc20aCond63() {
		__ractx._ra14adc20aThen64()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond75() bool {
	return __ractx.v22 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond78() bool {
	return errors.As(__ractx.v22, &__ractx.v34)
}
