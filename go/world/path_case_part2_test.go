package world

import "errors"

func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step20() {
	__ractx.v0.Fatalf("Read(Case/a.txt) = %v, want ErrNotExist + ErrCaseCollision", __ractx.v4)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then19() {
	__ractx._ra5ca5afa3Step20()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If16() {
	__ractx._ra5ca5afa3IfInit18()
	if __ractx._ra5ca5afa3Cond17() {
		__ractx._ra5ca5afa3Then19()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond22() bool {
	return __ractx.v6 != nil || __ractx.v5
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit23() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ExistsFile("case/A.txt")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step25() {
	__ractx.v0.Fatalf("ExistsFile(case/A.txt) = %v, %v; want false, nil", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then24() {
	__ractx._ra5ca5afa3Step25()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If21() {
	__ractx._ra5ca5afa3IfInit23()
	if __ractx._ra5ca5afa3Cond22() {
		__ractx._ra5ca5afa3Then24()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond27() bool {
	return !errors.Is(__ractx.v7, ErrCaseCollision)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit28() {
	__ractx.v7 = __ractx.v1.WriteBytes("case/A.txt", []byte("pwn"))
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step30() {
	__ractx.v0.Fatalf("WriteBytes(case/A.txt) = %v, want ErrCaseCollision", __ractx.v7)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then29() {
	__ractx._ra5ca5afa3Step30()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If26() {
	__ractx._ra5ca5afa3IfInit28()
	if __ractx._ra5ca5afa3Cond27() {
		__ractx._ra5ca5afa3Then29()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond32() bool {
	return !errors.Is(__ractx.v8, ErrCaseCollision)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit33() {
	__ractx.v8 = __ractx.v1.WriteBytes("case/new.txt", []byte("pwn"))
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step35() {
	__ractx.v0.Fatalf("WriteBytes(case/new.txt) = %v, want ErrCaseCollision", __ractx.v8)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then34() {
	__ractx._ra5ca5afa3Step35()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If31() {
	__ractx._ra5ca5afa3IfInit33()
	if __ractx._ra5ca5afa3Cond32() {
		__ractx._ra5ca5afa3Then34()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond37() bool {
	return !errors.Is(__ractx.v9, ErrCaseCollision)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit38() {
	__ractx.v9 = __ractx.v1.CreateDir("case")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step40() {
	__ractx.v0.Fatalf("CreateDir(case) = %v, want ErrCaseCollision", __ractx.v9)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then39() {
	__ractx._ra5ca5afa3Step40()
}
