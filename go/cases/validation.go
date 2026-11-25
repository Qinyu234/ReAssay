package cases

import (
	"fmt"
	"strings"
)

func (p Plan) Validate() error {
	if err := p.validateIdentity(); err != nil {
		return err
	}
	if err := p.validateVariants(); err != nil {
		return err
	}
	return p.validateEvidence()
}
func (p Plan) validateIdentity() (result1 error) {
	__ractx := &_raff88a9faCtx{v0: p}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raff88a9faRecoverReturn(value)
	}()
	defer func() {
		_raff88a9faRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raff88a9faCtx struct {
	v0     Plan
	t1     error
	v2     bool
	defers []func()
}

func (__ractx *_raff88a9faCtx) _raff88a9faCond2() bool {
	return !slugRE.MatchString(__ractx.v0.ID)
}
func (__ractx *_raff88a9faCtx) _raff88a9faThen3() {
	{
		__ractx.t1 = fmt.Errorf("invalid id %q", __ractx.v0.ID)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf1() {
	if __ractx._raff88a9faCond2() {
		__ractx._raff88a9faThen3()
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faCond5() bool {
	return !__ractx.v2
}
func (__ractx *_raff88a9faCtx) _raff88a9faIfInit6() {
	_, __ractx.v2 = allowedPrograms[__ractx.v0.Lang]
}
func (__ractx *_raff88a9faCtx) _raff88a9faThen7() {
	{
		__ractx.t1 = fmt.Errorf("%s: unsupported language %q", __ractx.v0.ID, __ractx.v0.Lang)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf4() {
	__ractx._raff88a9faIfInit6()
	if __ractx._raff88a9faCond5() {
		__ractx._raff88a9faThen7()
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faCond9() bool {
	return !strings.HasPrefix(__ractx.v0.ID, __ractx.v0.Lang+"-")
}
func (__ractx *_raff88a9faCtx) _raff88a9faThen10() {
	{
		__ractx.t1 = fmt.Errorf("%s: id must start with %s-", __ractx.v0.ID, __ractx.v0.Lang)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf8() {
	if __ractx._raff88a9faCond9() {
		__ractx._raff88a9faThen10()
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faCond12() bool {
	return strings.TrimSpace(__ractx.v0.Title) == "" || strings.TrimSpace(__ractx.v0.Description) == ""
}
func (__ractx *_raff88a9faCtx) _raff88a9faThen13() {
	{
		__ractx.t1 = fmt.Errorf("%s: title and description are required", __ractx.v0.ID)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf11() {
	if __ractx._raff88a9faCond12() {
		__ractx._raff88a9faThen13()
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faCond15() bool {
	return __ractx.v0.TimeoutSeconds < 10 || __ractx.v0.TimeoutSeconds > 900
}
