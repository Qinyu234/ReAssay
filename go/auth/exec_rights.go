package auth

import "fmt"

func (r Rights) AllowsExec(program string) (result1 error) {
	__ractx := &_ra5832754eCtx{v0: r, v1: program}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra5832754eRecoverReturn(value)
	}()
	defer func() {
		_ra5832754eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5832754eCtx struct {
	v0     Rights
	v1     string
	t2     error
	defers []func()
}

func (__ractx *_ra5832754eCtx) _ra5832754eCond2() bool {
	return len(__ractx.v0.exec) == 0
}
func (__ractx *_ra5832754eCtx) _ra5832754eThen3() {
	{
		__ractx.t2 = fmt.Errorf("exec denied for %q: this session has no exec rights", __ractx.v1)
		panic(_ra5832754eReturn)
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eIf1() {
	if __ractx._ra5832754eCond2() {
		__ractx._ra5832754eThen3()
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eCond5() bool {
	return __ractx.v0.maxAtoms == 0
}
func (__ractx *_ra5832754eCtx) _ra5832754eThen6() {
	{
		__ractx.t2 = fmt.Errorf("exec denied for %q: this session's atom budget is 0 (0 means no exec)", __ractx.v1)
		panic(_ra5832754eReturn)
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eIf4() {
	if __ractx._ra5832754eCond5() {
		__ractx._ra5832754eThen6()
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eCond8() bool {
	return __ractx.v0.maxAtoms < unlimitedBudget
}
func (__ractx *_ra5832754eCtx) _ra5832754eThen9() {
	{
		__ractx.t2 = fmt.Errorf("exec denied for %q: this session's atom budget %d is invalid",
			__ractx.v1, __ractx.v0.maxAtoms)
		panic(_ra5832754eReturn)
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eIf7() {
	if __ractx._ra5832754eCond8() {
		__ractx._ra5832754eThen9()
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eCond11() bool {
	return !validExecName(__ractx.v1)
}
func (__ractx *_ra5832754eCtx) _ra5832754eThen12() {
	{
		__ractx.t2 = fmt.Errorf("exec denied for %q: the program name must be a bare name wit"+
			"h no path separators", __ractx.v1)
		panic(_ra5832754eReturn)
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eIf10() {
	if __ractx._ra5832754eCond11() {
		__ractx._ra5832754eThen12()
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eCond14() bool {
	return !containsString(__ractx.v0.exec, __ractx.v1)
}
func (__ractx *_ra5832754eCtx) _ra5832754eThen15() {
	{
		__ractx.t2 = fmt.Errorf("exec denied for %q: not in this session's executable list %s",
			__ractx.v1, formatList(__ractx.v0.exec))
		panic(_ra5832754eReturn)
	}
}
func (__ractx *_ra5832754eCtx) _ra5832754eIf13() {
	if __ractx._ra5832754eCond14() {
		__ractx._ra5832754eThen15()
	}
}
