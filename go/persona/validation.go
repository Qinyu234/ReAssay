package persona

import (
	"fmt"
	"strings"
)

func validateSkill(skill Skill) (result1 error) {
	__ractx := &_rabfad6c03Ctx{v0: skill}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rabfad6c03RecoverReturn(value)
	}()
	defer func() {
		_rabfad6c03RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabfad6c03Ctx struct {
	v0     Skill
	t1     error
	v2     string
	defers []func()
	t4     []string
}

func (__ractx *_rabfad6c03Ctx) _rabfad6c03Cond2() bool {
	return !validID(__ractx.v0.ID)
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Then3() {
	{
		__ractx.t1 = fmt.Errorf("%w: skill id %q", ErrInvalid, __ractx.v0.ID)
		panic(_rabfad6c03Return)
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03If1() {
	if __ractx._rabfad6c03Cond2() {
		__ractx._rabfad6c03Then3()
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Cond5() bool {
	return strings.TrimSpace(__ractx.v0.Name) == ""
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Then6() {
	{
		__ractx.t1 = fmt.Errorf("%w: skill %q is missing a name", ErrInvalid, __ractx.v0.ID)
		panic(_rabfad6c03Return)
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03If4() {
	if __ractx._rabfad6c03Cond5() {
		__ractx._rabfad6c03Then6()
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Cond8() bool {
	return strings.TrimSpace(__ractx.v0.Instructions) == ""
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Then9() {
	{
		__ractx.t1 = fmt.Errorf("%w: skill %q is missing instructions", ErrInvalid, __ractx.v0.ID)
		panic(_rabfad6c03Return)
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03If7() {
	if __ractx._rabfad6c03Cond8() {
		__ractx._rabfad6c03Then9()
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03RangeValue11() {
	__ractx.t4 = __ractx.v0.Tools
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Cond14() bool {
	return strings.TrimSpace(__ractx.v2) == ""
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Then15() {
	{
		__ractx.t1 = fmt.Errorf("%w: skill %q has an empty tool name", ErrInvalid, __ractx.v0.ID)
		panic(_rabfad6c03Return)
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03If13() {
	if __ractx._rabfad6c03Cond14() {
		__ractx._rabfad6c03Then15()
	}
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Loop12() {
	__ractx._rabfad6c03If13()
}
func (__ractx *_rabfad6c03Ctx) _rabfad6c03Range10() {
	__ractx._rabfad6c03RangeValue11()
	for _, __ractx.v2 = range __ractx.t4 {
		if _rabfad6c03RunLoop(1, func() {
			__ractx._rabfad6c03Loop12()
		}) {
			return
		}
	}
}
