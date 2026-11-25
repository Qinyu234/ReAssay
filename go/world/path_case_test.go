package world

import (
	"errors"
	"io/fs"
	"testing"
)

func TestCaseMismatchIsRejected(t *testing.T) {
	__ractx := &_ra5ca5afa3Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5ca5afa3RecoverReturn(value)
	}()
	defer func() {
		_ra5ca5afa3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5ca5afa3Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     bool
	v6     error
	v7     error
	v8     error
	v9     error
	v10    string
	v11    error
	v12    error
	v13    error
	v14    error
	defers []func()
}

func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond3() bool {
	return !caseInsensitiveFS(__ractx.v0, __ractx.v1.Root())
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step5() {
	__ractx.v0.Skip("filesystem is case-sensitive; case-collision attack does not apply")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then4() {
	__ractx._ra5ca5afa3Step5()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If2() {
	if __ractx._ra5ca5afa3Cond3() {
		__ractx._ra5ca5afa3Then4()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond7() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit8() {
	__ractx.v2 = __ractx.v1.WriteBytes("Case/A.txt", []byte("original"))
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then9() {
	__ractx._ra5ca5afa3Step10()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If6() {
	__ractx._ra5ca5afa3IfInit8()
	if __ractx._ra5ca5afa3Cond7() {
		__ractx._ra5ca5afa3Then9()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond12() bool {
	return !errors.Is(__ractx.v3, fs.ErrNotExist) || !errors.Is(__ractx.v3, ErrCaseCollision)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit13() {
	_, __ractx.v3 = __ractx.v1.Read("case/A.txt")
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Step15() {
	__ractx.v0.Fatalf("Read(case/A.txt) = %v, want ErrNotExist + ErrCaseCollision", __ractx.v3)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Then14() {
	__ractx._ra5ca5afa3Step15()
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3If11() {
	__ractx._ra5ca5afa3IfInit13()
	if __ractx._ra5ca5afa3Cond12() {
		__ractx._ra5ca5afa3Then14()
	}
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3Cond17() bool {
	return !errors.Is(__ractx.v4, fs.ErrNotExist) || !errors.Is(__ractx.v4, ErrCaseCollision)
}
func (__ractx *_ra5ca5afa3Ctx) _ra5ca5afa3IfInit18() {
	_, __ractx.v4 = __ractx.v1.Read("Case/a.txt")
}
