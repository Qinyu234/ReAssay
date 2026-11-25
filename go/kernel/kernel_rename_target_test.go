package kernel

import (
	"errors"
	"testing"
)

func TestRenameFileRejectsExistingTarget(t *testing.T) {
	__ractx := &_ra48e1930Ctx{v0: t}
	defer func() {
		value := recover()
		_ra48e1930RecoverReturn(value)
	}()
	defer func() {
		_ra48e1930RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra48e1930Ctx struct {
	v0     *testing.T
	v1     *K
	v2     string
	v3     string
	v4     error
	v5     error
	v6     string
	v7     string
	defers []func()
	t9     map[string]string
}

func (__ractx *_ra48e1930Ctx) _ra48e1930Step1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_ra48e1930Ctx) _ra48e1930RangeValue3() {
	__ractx.t9 = map[string]string{"a.txt": "one", "b.txt": "two"}
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra48e1930Ctx) _ra48e1930IfInit7() {
	_, __ractx.v4 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, __ractx.v2, []byte(__ractx.v3), "")
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Step9() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Then8() {
	__ractx._ra48e1930Step9()
}
func (__ractx *_ra48e1930Ctx) _ra48e1930If5() {
	__ractx._ra48e1930IfInit7()
	if __ractx._ra48e1930Cond6() {
		__ractx._ra48e1930Then8()
	}
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Loop4() {
	__ractx._ra48e1930If5()
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Range2() {
	__ractx._ra48e1930RangeValue3()
	for __ractx.v2, __ractx.v3 = range __ractx.t9 {
		if _ra48e1930RunLoop(1, func() {
			__ractx._ra48e1930Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Cond11() bool {
	return !errors.Is(__ractx.v5, ErrTargetExists)
}
func (__ractx *_ra48e1930Ctx) _ra48e1930IfInit12() {
	_, __ractx.v5 = __ractx.v1.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "b.txt")
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Step14() {
	__ractx.v0.Fatalf("an existing target should be rejected, got %v", __ractx.v5)
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Then13() {
	__ractx._ra48e1930Step14()
}
func (__ractx *_ra48e1930Ctx) _ra48e1930If10() {
	__ractx._ra48e1930IfInit12()
	if __ractx._ra48e1930Cond11() {
		__ractx._ra48e1930Then13()
	}
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Cond16() bool {
	return __ractx.v6 != "one"
}
func (__ractx *_ra48e1930Ctx) _ra48e1930IfInit17() {
	__ractx.v6 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
func (__ractx *_ra48e1930Ctx) _ra48e1930Step19() {
	__ractx.v0.Fatalf("source content after failure = %q", __ractx.v6)
}
