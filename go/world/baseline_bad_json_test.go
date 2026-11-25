package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadBaselineBadJSON(t *testing.T) {
	__ractx := &_ra6cd4596Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6cd4596RecoverReturn(value)
	}()
	defer func() {
		_ra6cd4596RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6cd4596Ctx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     error
	v4     error
	v5     string
	defers []func()
	t7     []string
}

func (__ractx *_ra6cd4596Ctx) _ra6cd4596Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = filepath.Join(__ractx.v1.State(), "baseline.json")
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596IfInit4() {
	__ractx.v3 = os.WriteFile(__ractx.v2, []byte("{not json"), 0o644)
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Then5() {
	__ractx._ra6cd4596Step6()
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596If2() {
	__ractx._ra6cd4596IfInit4()
	if __ractx._ra6cd4596Cond3() {
		__ractx._ra6cd4596Then5()
	}
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Step7() {
	_, _, _, __ractx.v4 = __ractx.v1.LoadBaseline()
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Cond9() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Step11() {
	__ractx.v0.Fatal("malformed JSON must error instead of pretending there is no baseline")
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Then10() {
	__ractx._ra6cd4596Step11()
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596If8() {
	if __ractx._ra6cd4596Cond9() {
		__ractx._ra6cd4596Then10()
	}
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Cond13() bool {
	return !strings.Contains(__ractx.v4.Error(), "failed to parse baseline.json")
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Step15() {
	__ractx.v0.Fatalf("error text = %q, missing \"failed to parse baseline.json\"", __ractx.v4)
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Then14() {
	__ractx._ra6cd4596Step15()
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596If12() {
	if __ractx._ra6cd4596Cond13() {
		__ractx._ra6cd4596Then14()
	}
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596RangeValue17() {
	__ractx.t7 = []string{__ractx.v1.Root(), filepath.ToSlash(__ractx.v1.Root()), __ractx.v1.State()}
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Cond20() bool {
	return __ractx.v5 != "" && strings.Contains(__ractx.v4.Error(), __ractx.v5)
}
func (__ractx *_ra6cd4596Ctx) _ra6cd4596Step22() {
	__ractx.v0.Fatalf("error message leaks the host path %q: %v", __ractx.v5, __ractx.v4)
}
