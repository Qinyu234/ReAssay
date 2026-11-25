package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (__ractx *_ra376002a4Ctx) _ra376002a4Step14() {
	__ractx.v6 = __ractx.v0.root
}
func (__ractx *_ra376002a4Ctx) _ra376002a4RangeValue16() {
	__ractx.t15 = __ractx.v4[:len(__ractx.v4)-1]
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Step18() {
	__ractx.v8 = filepath.Join(__ractx.v6, __ractx.v7)
	__ractx.v9, __ractx.v10 = os.Lstat(__ractx.v8)
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Case20() bool {
	return __ractx.v10 == nil
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Cond23() bool {
	return !__ractx.v9.IsDir()
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Then24() {
	{
		__ractx.t2, __ractx.t3 = "", ErrInvalidPath
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4If22() {
	if __ractx._ra376002a4Cond23() {
		__ractx._ra376002a4Then24()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4CaseBody21() {
	__ractx._ra376002a4If22()
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Case25() bool {
	return errors.Is(__ractx.v10, fs.ErrNotExist)
}
func (__ractx *_ra376002a4Ctx) _ra376002a4CaseBody26() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v10
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4SwitchDefault27() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v10
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Case28() {
	if __ractx._ra376002a4Case25() {
		__ractx._ra376002a4CaseBody26()
		return
	} else {
		__ractx._ra376002a4SwitchDefault27()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Case29() {
	if __ractx._ra376002a4Case20() {
		__ractx._ra376002a4CaseBody21()
		return
	} else {
		__ractx._ra376002a4Case28()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Switch19() {
	__ractx._ra376002a4Case29()
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Step30() {
	__ractx.v6 = __ractx.v8
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Loop17() {
	__ractx._ra376002a4Step18()
	__ractx._ra376002a4Switch19()
	__ractx._ra376002a4Step30()
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Range15() {
	__ractx._ra376002a4RangeValue16()
	for _, __ractx.v7 = range __ractx.t15 {
		if _ra376002a4RunLoop(2, func() {
			__ractx._ra376002a4Loop17()
		}) {
			return
		}
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Step31() {
	__ractx.v11, __ractx.v12 = filepath.EvalSymlinks(__ractx.v6)
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Cond33() bool {
	return __ractx.v12 != nil
}
