package cases

import (
	"fmt"
	"os"
	"strings"
)

func Enabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(RunEnv))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
func ValidateSuite(root string) (result1 []Plan, result2 error) {
	__ractx := &_rad570d438Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rad570d438RecoverReturn(value)
	}()
	defer func() {
		_rad570d438RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad570d438Ctx struct {
	v0     string
	t1     []Plan
	t2     error
	v3     []string
	v4     error
	v5     []Plan
	v6     map[string]int
	v7     map[string]bool
	v8     string
	v9     Plan
	v10    error
	v11    string
	defers []func()
	t13    []string
	t14    []string
}

func (__ractx *_rad570d438Ctx) _rad570d438Step1() {
	__ractx.v3, __ractx.v4 = Discover(__ractx.v0)
}
func (__ractx *_rad570d438Ctx) _rad570d438Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad570d438Ctx) _rad570d438Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_rad570d438Return)
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438If2() {
	if __ractx._rad570d438Cond3() {
		__ractx._rad570d438Then4()
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438Step5() {
	__ractx.v5 = make([]Plan, 0, len(__ractx.v3))
	__ractx.v6 = make(map[string]int)
	__ractx.v7 = make(map[string]bool)
}
func (__ractx *_rad570d438Ctx) _rad570d438RangeValue7() {
	__ractx.t13 = __ractx.v3
}
func (__ractx *_rad570d438Ctx) _rad570d438Step9() {
	__ractx.v9, __ractx.v10 = Load(__ractx.v8)
}
func (__ractx *_rad570d438Ctx) _rad570d438Cond11() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rad570d438Ctx) _rad570d438Then12() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v10
		panic(_rad570d438Return)
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438If10() {
	if __ractx._rad570d438Cond11() {
		__ractx._rad570d438Then12()
	}
}
func (__ractx *_rad570d438Ctx) _rad570d438Cond14() bool {
	return __ractx.v7[__ractx.v9.ID]
}
func (__ractx *_rad570d438Ctx) _rad570d438Then15() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("duplicate case id %q", __ractx.v9.ID)
		panic(_rad570d438Return)
	}
}
