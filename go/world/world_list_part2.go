package world

import "path/filepath"

func (__ractx *_raf64cd877Ctx) _raf64cd877Then17() {
	panic(_raf64cd877Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If15() {
	if __ractx._raf64cd877Cond16() {
		__ractx._raf64cd877Then17()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Step18() {
	__ractx.v10, __ractx.v9 = filepath.Rel(__ractx.v0.root, __ractx.v7)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond20() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then21() {
	{
		__ractx.t3 = __ractx.v9
		panic(_raf64cd877Return)
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If19() {
	if __ractx._raf64cd877Cond20() {
		__ractx._raf64cd877Then21()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Step22() {
	__ractx.v10 = filepath.ToSlash(__ractx.v10)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond24() bool {
	return __ractx.v8.IsDir()
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond27() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raf64cd877Ctx) _raf64cd877IfInit28() {
	__ractx.v11 = __ractx.v0.collect(__ractx.v7, __ractx.v2)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then29() {
	{
		__ractx.t3 = __ractx.v11
		panic(_raf64cd877Return)
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If26() {
	__ractx._raf64cd877IfInit28()
	if __ractx._raf64cd877Cond27() {
		__ractx._raf64cd877Then29()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then25() {
	__ractx._raf64cd877If26()
	panic(_raf64cd877Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If23() {
	if __ractx._raf64cd877Cond24() {
		__ractx._raf64cd877Then25()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Cond31() bool {
	return !__ractx.v8.Mode().IsRegular() || __ractx.v0.IsHidden(__ractx.v10)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Then32() {
	panic(_raf64cd877Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf64cd877Ctx) _raf64cd877If30() {
	if __ractx._raf64cd877Cond31() {
		__ractx._raf64cd877Then32()
	}
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Step33() {
	*__ractx.v2 = append(*__ractx.v2, __ractx.v10)
}
func (__ractx *_raf64cd877Ctx) _raf64cd877Loop7() {
	__ractx._raf64cd877If8()
	__ractx._raf64cd877Step11()
	__ractx._raf64cd877If12()
	__ractx._raf64cd877If15()
	__ractx._raf64cd877Step18()
	__ractx._raf64cd877If19()
	__ractx._raf64cd877Step22()
	__ractx._raf64cd877If23()
	__ractx._raf64cd877If30()
	__ractx._raf64cd877Step33()
}
