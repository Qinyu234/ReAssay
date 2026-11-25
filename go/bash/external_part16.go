package bash

import (
	"errors"
	"fmt"
)

func (__ractx *_ra14adc20aCtx) _ra14adc20aIfInit37() {
	__ractx.v24 = resetScratch(__ractx.v1)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen38() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23,
			1, nil, errors.Join(ErrWorldMayBeDirty,
				fmt.Errorf("cannot reset .reassay/tmp after the external program returne"+
					"d: %w; this change was not recorded in the command chain", __ractx.v24))
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf35() {
	__ractx._ra14adc20aIfInit37()
	if __ractx._ra14adc20aCond36() {
		__ractx._ra14adc20aThen38()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep39() {
	__ractx.v25, __ractx.v11 = takeFingerprint(__ractx.v1)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond41() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen42() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23,
			1, nil, errors.Join(ErrWorldMayBeDirty,
				fmt.Errorf("cannot fingerprint .reassay/ after the external program retu"+
					"rned: %w; this change was not recorded in the command chain "+
					"(cannot confirm the root of reversibility was untouched)", __ractx.v11))
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf40() {
	if __ractx._ra14adc20aCond41() {
		__ractx._ra14adc20aThen42()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond44() bool {
	return __ractx.v15.Digest != __ractx.v25.Digest
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen45() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, 1, nil, stateTamperedError(__ractx.v15, __ractx.v25)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf43() {
	if __ractx._ra14adc20aCond44() {
		__ractx._ra14adc20aThen45()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep46() {
	__ractx.v26, __ractx.v11 = scanLinks(__ractx.v1)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond48() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen49() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23,
			1, nil, errors.Join(ErrWorldMayBeDirty,
				fmt.Errorf("cannot scan the world's links after the external program ret"+
					"urned: %w; cannot confirm it did not take a path outside the"+
					" world, so this change was not recorded in the command chain", __ractx.v11))
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf47() {
	if __ractx._ra14adc20aCond48() {
		__ractx._ra14adc20aThen49()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond51() bool {
	return len(__ractx.v27) > 0
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIfInit52() {
	__ractx.v27 = linksAdded(__ractx.v14, __ractx.v26)
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen53() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, 1, nil, linkTamperedError(__ractx.v27)
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf50() {
	__ractx._ra14adc20aIfInit52()
	if __ractx._ra14adc20aCond51() {
		__ractx._ra14adc20aThen53()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aStep54() {
	__ractx.v28, __ractx.v11 = __ractx.v1.Capture()
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aCond56() bool {
	return __ractx.v11 != nil
}
