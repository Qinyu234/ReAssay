package world

import (
	"errors"
	"io/fs"
	"os"
)

func (__ractx *_raf91109f3Ctx) _raf91109f3Step13() {
	__ractx.v8 = false
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond15() bool {
	return __ractx.v10 == nil
}
func (__ractx *_raf91109f3Ctx) _raf91109f3IfInit16() {
	__ractx.v9, __ractx.v10 = os.Lstat(__ractx.v7)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Step18() {
	__ractx.v11, __ractx.v12 = os.Lstat(__ractx.v4)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond20() bool {
	return __ractx.v12 != nil
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then21() {
	{
		__ractx.t3 = __ractx.v12
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If19() {
	if __ractx._raf91109f3Cond20() {
		__ractx._raf91109f3Then21()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond23() bool {
	return !os.SameFile(__ractx.v11, __ractx.v9)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then24() {
	{
		__ractx.t3 = ErrRenameTargetExists
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If22() {
	if __ractx._raf91109f3Cond23() {
		__ractx._raf91109f3Then24()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Step25() {
	__ractx.v8 = true
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then17() {
	__ractx._raf91109f3Step18()
	__ractx._raf91109f3If19()
	__ractx._raf91109f3If22()
	__ractx._raf91109f3Step25()
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If14() {
	__ractx._raf91109f3IfInit16()
	if __ractx._raf91109f3Cond15() {
		__ractx._raf91109f3Then17()
		return
	} else {
		__ractx._raf91109f3Else26()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond28() bool {
	return !errors.Is(__ractx.v10, fs.ErrNotExist)
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Then29() {
	{
		__ractx.t3 = __ractx.v10
		panic(_raf91109f3Return)
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3If27() {
	if __ractx._raf91109f3Cond28() {
		__ractx._raf91109f3Then29()
	}
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Else26() {
	__ractx._raf91109f3If27()
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond31() bool {
	return !__ractx.v8
}
func (__ractx *_raf91109f3Ctx) _raf91109f3Cond34() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf91109f3Ctx) _raf91109f3IfInit35() {
	__ractx.v13 = __ractx.v0.clearHiddenMarker(__ractx.v2)
}
