package cases

import (
	"fmt"
	"strings"
)

func _raff88a9faAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raff88a9faAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (p Plan) validateEvidence() (result1 error) {
	__ractx := &_ra540dfc14Ctx{v0: p}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra540dfc14RecoverReturn(value)
	}()
	defer func() {
		_ra540dfc14RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra540dfc14Ctx struct {
	v0     Plan
	t1     error
	v2     string
	v3     string
	v4     string
	defers []func()
	t6     []string
	t7     []string
	t8     []string
}

func (__ractx *_ra540dfc14Ctx) _ra540dfc14Cond2() bool {
	return len(__ractx.v0.Acceptance) == 0 || len(__ractx.v0.SourceFiles) < 3
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Then3() {
	{
		__ractx.t1 = fmt.Errorf("%s: acceptance evidence and three source files are required", __ractx.v0.ID)
		panic(_ra540dfc14Return)
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14If1() {
	if __ractx._ra540dfc14Cond2() {
		__ractx._ra540dfc14Then3()
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14RangeValue5() {
	__ractx.t6 = __ractx.v0.Acceptance
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Cond8() bool {
	return strings.TrimSpace(__ractx.v2) == ""
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Then9() {
	{
		__ractx.t1 = fmt.Errorf("%s: acceptance entries cannot be empty", __ractx.v0.ID)
		panic(_ra540dfc14Return)
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14If7() {
	if __ractx._ra540dfc14Cond8() {
		__ractx._ra540dfc14Then9()
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Loop6() {
	__ractx._ra540dfc14If7()
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Range4() {
	__ractx._ra540dfc14RangeValue5()
	for _, __ractx.v2 = range __ractx.t6 {
		if _ra540dfc14RunLoop(1, func() {
			__ractx._ra540dfc14Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14RangeValue11() {
	__ractx.t7 = __ractx.v0.SourceFiles
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Cond14() bool {
	return !safeRelative(__ractx.v3)
}
