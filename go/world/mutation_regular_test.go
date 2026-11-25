package world

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckRegularRejectsNonRegular(t *testing.T) {
	__ractx := &_ra2b1a130Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2b1a130RecoverReturn(value)
	}()
	defer func() {
		_ra2b1a130RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2b1a130Ctx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     string
	v4     error
	v5     error
	v6     string
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Cond3() bool {
	return !errors.Is(__ractx.v2, ErrNotRegular)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130IfInit4() {
	__ractx.v2 = checkRegular(__ractx.v1)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step6() {
	__ractx.v0.Fatalf("checkRegular(directory) = %v, want ErrNotRegular", __ractx.v2)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Then5() {
	__ractx._ra2b1a130Step6()
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130If2() {
	__ractx._ra2b1a130IfInit4()
	if __ractx._ra2b1a130Cond3() {
		__ractx._ra2b1a130Then5()
	}
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step7() {
	__ractx.v3 = filepath.Join(__ractx.v1, "a.txt")
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130IfInit10() {
	__ractx.v4 = os.WriteFile(__ractx.v3, []byte("x"), 0o644)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step12() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Then11() {
	__ractx._ra2b1a130Step12()
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130If8() {
	__ractx._ra2b1a130IfInit10()
	if __ractx._ra2b1a130Cond9() {
		__ractx._ra2b1a130Then11()
	}
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130IfInit15() {
	__ractx.v5 = checkRegular(__ractx.v3)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step17() {
	__ractx.v0.Fatalf("checkRegular(regular file) = %v, want nil", __ractx.v5)
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Then16() {
	__ractx._ra2b1a130Step17()
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130If13() {
	__ractx._ra2b1a130IfInit15()
	if __ractx._ra2b1a130Cond14() {
		__ractx._ra2b1a130Then16()
	}
}
func (__ractx *_ra2b1a130Ctx) _ra2b1a130Step18() {
	__ractx.v6 = filepath.Join(__ractx.v1, "link.txt")
}
