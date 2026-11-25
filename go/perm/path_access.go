package perm

import "fmt"

func (c Capability) AllowsRead(path string) error {
	if !c.hasKind(KindRead) {
		return fmt.Errorf("denied read %q: the capability has no read permission", path)
	}
	if err := c.withinPathScope(path); err != nil {
		return err
	}
	return c.rights.AllowsRead(path)
}
func (c Capability) AllowsWrite(path string) error {
	if !c.hasKind(KindWrite) {
		return fmt.Errorf("denied write %q: the capability has no write permission", path)
	}
	if err := c.withinPathScope(path); err != nil {
		return err
	}
	return c.rights.AllowsWrite(path)
}
func (c Capability) AllowsExec(program string) error {
	if !c.hasKind(KindExecute) {
		return fmt.Errorf("denied execute %q: the capability has no execute permission", program)
	}
	return c.rights.AllowsExec(program)
}
func (c Capability) hasKind(kind Kind) bool {
	for _, existing := range c.kinds {
		if existing == kind {
			return true
		}
	}
	return false
}
func (c Capability) withinPathScope(path string) (result1 error) {
	__ractx := &_ra59445e3bCtx{v0: c, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra59445e3bRecoverReturn(value)
	}()
	defer func() {
		_ra59445e3bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra59445e3bCtx struct {
	v0     Capability
	v1     string
	t2     error
	v3     string
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_ra59445e3bCtx) _ra59445e3bCond2() bool {
	return __ractx.v0.scope.PathPrefix == ""
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bThen3() {
	{
		__ractx.t2 = nil
		panic(_ra59445e3bReturn)
	}
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bIf1() {
	if __ractx._ra59445e3bCond2() {
		__ractx._ra59445e3bThen3()
	}
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bStep4() {
	__ractx.v3, __ractx.v4 = normalizePrefix(__ractx.v1)
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bThen7() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra59445e3bReturn)
	}
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bIf5() {
	if __ractx._ra59445e3bCond6() {
		__ractx._ra59445e3bThen7()
	}
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra59445e3bCtx) _ra59445e3bIfInit10() {
	__ractx.v5 = prefixWithin(__ractx.v0.scope.PathPrefix, __ractx.v3)
}
