package world

import (
	"errors"
	"io/fs"
	"os"
)

func (__ractx *_ra17ec3522Ctx) _ra17ec3522Then3() {
	{
		__ractx.t2, __ractx.t3 = false, nil
		panic(_ra17ec3522Return)
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522If1() {
	if __ractx._ra17ec3522Cond2() {
		__ractx._ra17ec3522Then3()
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Step4() {
	__ractx.v4, __ractx.v5 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Cond9() bool {
	return errors.Is(__ractx.v5, fs.ErrNotExist)
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Then10() {
	{
		__ractx.t2, __ractx.t3 = false, nil
		panic(_ra17ec3522Return)
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522If8() {
	if __ractx._ra17ec3522Cond9() {
		__ractx._ra17ec3522Then10()
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Then7() {
	__ractx._ra17ec3522If8()
	{
		__ractx.t2, __ractx.t3 = false, __ractx.v5
		panic(_ra17ec3522Return)
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522If5() {
	if __ractx._ra17ec3522Cond6() {
		__ractx._ra17ec3522Then7()
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Step11() {
	_, __ractx.v5 = os.Lstat(__ractx.v4)
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Cond13() bool {
	return errors.Is(__ractx.v5, fs.ErrNotExist)
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Then14() {
	{
		__ractx.t2, __ractx.t3 = false, nil
		panic(_ra17ec3522Return)
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522If12() {
	if __ractx._ra17ec3522Cond13() {
		__ractx._ra17ec3522Then14()
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Cond16() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Then17() {
	{
		__ractx.t2, __ractx.t3 = false, __ractx.v5
		panic(_ra17ec3522Return)
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522If15() {
	if __ractx._ra17ec3522Cond16() {
		__ractx._ra17ec3522Then17()
	}
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522IfInit20() {
	__ractx.v6 = checkRegular(__ractx.v4)
}
func (__ractx *_ra17ec3522Ctx) _ra17ec3522Then21() {
	{
		__ractx.t2, __ractx.t3 = false, __ractx.v6
		panic(_ra17ec3522Return)
	}
}
