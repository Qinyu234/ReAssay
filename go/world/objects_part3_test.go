package world

import "os"

func (__ractx *_ra72dd139Ctx) _ra72dd139Step2() {
	__ractx.v3, __ractx.v4 = __ractx.v1.objects.put(__ractx.v2)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Then5() {
	__ractx._ra72dd139Step6()
}
func (__ractx *_ra72dd139Ctx) _ra72dd139If3() {
	if __ractx._ra72dd139Cond4() {
		__ractx._ra72dd139Then5()
	}
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step7() {
	__ractx.v5, __ractx.v4 = os.ReadFile(__ractx.v1.objects.blobPath(__ractx.v3))
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Then10() {
	__ractx._ra72dd139Step11()
}
func (__ractx *_ra72dd139Ctx) _ra72dd139If8() {
	if __ractx._ra72dd139Cond9() {
		__ractx._ra72dd139Then10()
	}
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Cond13() bool {
	return !hasZstdMagic(__ractx.v5)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step15() {
	__ractx.v0.Fatalf("compressible large text should be stored as a zstd frame, bu"+"t it starts with %x",
		__ractx.v5[:min(4, len(__ractx.v5))])
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Then14() {
	__ractx._ra72dd139Step15()
}
func (__ractx *_ra72dd139Ctx) _ra72dd139If12() {
	if __ractx._ra72dd139Cond13() {
		__ractx._ra72dd139Then14()
	}
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Cond17() bool {
	return len(__ractx.v5) >= len(__ractx.v2)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step19() {
	__ractx.v0.Fatalf("zstd frame is %d bytes, not smaller than the original %d bytes", len(__ractx.v5), len(__ractx.v2))
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Then18() {
	__ractx._ra72dd139Step19()
}
func (__ractx *_ra72dd139Ctx) _ra72dd139If16() {
	if __ractx._ra72dd139Cond17() {
		__ractx._ra72dd139Then18()
	}
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step20() {
	__ractx.v6, __ractx.v7, __ractx.v4 = __ractx.v1.objects.get(__ractx.v3)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Cond22() bool {
	return __ractx.v4 != nil || !__ractx.v7
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Step24() {
	__ractx.v0.Fatalf("get = (%q, %v, %v)", __ractx.v6, __ractx.v7, __ractx.v4)
}
func (__ractx *_ra72dd139Ctx) _ra72dd139Then23() {
	__ractx._ra72dd139Step24()
}
func (__ractx *_ra72dd139Ctx) _ra72dd139If21() {
	if __ractx._ra72dd139Cond22() {
		__ractx._ra72dd139Then23()
	}
}
