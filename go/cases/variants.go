package cases

import "fmt"

func (p Plan) validateVariants() (result1 error) {
	__ractx := &_rafaae914Ctx{v0: p}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafaae914RecoverReturn(value)
	}()
	defer func() {
		_rafaae914RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafaae914Ctx struct {
	v0     Plan
	t1     error
	v2     Variant
	v3     error
	v4     map[string]bool
	v5     Command
	v6     error
	v7     error
	defers []func()
	t9     []Variant
	t10    []Command
}

func (__ractx *_rafaae914Ctx) _rafaae914RangeValue2() {
	__ractx.t9 = __ractx.v0.variants()
}
func (__ractx *_rafaae914Ctx) _rafaae914Cond5() bool {
	return !slugRE.MatchString(__ractx.v2.Name)
}
func (__ractx *_rafaae914Ctx) _rafaae914Then6() {
	{
		__ractx.t1 = fmt.Errorf("%s: invalid variant name %q", __ractx.v0.ID, __ractx.v2.Name)
		panic(_rafaae914Return)
	}
}
func (__ractx *_rafaae914Ctx) _rafaae914If4() {
	if __ractx._rafaae914Cond5() {
		__ractx._rafaae914Then6()
	}
}
func (__ractx *_rafaae914Ctx) _rafaae914Cond8() bool {
	return len(__ractx.v2.Commands) == 0
}
func (__ractx *_rafaae914Ctx) _rafaae914Then9() {
	{
		__ractx.t1 = fmt.Errorf("%s: variant %s has no commands", __ractx.v0.ID, __ractx.v2.Name)
		panic(_rafaae914Return)
	}
}
func (__ractx *_rafaae914Ctx) _rafaae914If7() {
	if __ractx._rafaae914Cond8() {
		__ractx._rafaae914Then9()
	}
}
func (__ractx *_rafaae914Ctx) _rafaae914Cond11() bool {
	return len(__ractx.v2.Probe) > 0
}
func (__ractx *_rafaae914Ctx) _rafaae914Cond14() bool {
	return __ractx.v0.Lang != LanguageTS
}
func (__ractx *_rafaae914Ctx) _rafaae914Then15() {
	{
		__ractx.t1 = fmt.Errorf("%s: only TypeScript variants may have a probe", __ractx.v0.ID)
		panic(_rafaae914Return)
	}
}
func (__ractx *_rafaae914Ctx) _rafaae914If13() {
	if __ractx._rafaae914Cond14() {
		__ractx._rafaae914Then15()
	}
}
func (__ractx *_rafaae914Ctx) _rafaae914Cond17() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rafaae914Ctx) _rafaae914IfInit18() {
	__ractx.v3 = validateArgv(__ractx.v0.ID, __ractx.v2.Name, __ractx.v2.Probe)
}
func (__ractx *_rafaae914Ctx) _rafaae914Then19() {
	{
		__ractx.t1 = __ractx.v3
		panic(_rafaae914Return)
	}
}
