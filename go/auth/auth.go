package auth

import "fmt"

const unlimitedBudget = -1

type Rights struct {
	read     []string
	write    []string
	exec     []string
	net      bool
	maxBytes int64
	maxAtoms int
}
type Options struct {
	Read     []string
	Write    []string
	Exec     []string
	Net      bool
	MaxBytes int64
	MaxAtoms int
}

func Grant(opts Options) (result1 Rights, result2 error) {
	__ractx := &_ra3980ddedCtx{v0: opts}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra3980ddedRecoverReturn(value)
	}()
	defer func() {
		_ra3980ddedRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3980ddedCtx struct {
	v0     Options
	t1     Rights
	t2     error
	v3     string
	v4     bool
	v5     string
	v6     bool
	v7     string
	defers []func()
	t9     []string
	t10    []string
	t11    []string
}

func (__ractx *_ra3980ddedCtx) _ra3980ddedCond2() bool {
	return __ractx.v0.MaxBytes < unlimitedBudget
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedThen3() {
	{
		__ractx.t1, __ractx.t2 = Rights{},
			fmt.Errorf("invalid grant: MaxBytes=%d must be -1 (no limit), 0 (no writ"+"es), or a positive number",
				__ractx.v0.MaxBytes)
		panic(_ra3980ddedReturn)
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedIf1() {
	if __ractx._ra3980ddedCond2() {
		__ractx._ra3980ddedThen3()
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedCond5() bool {
	return __ractx.v0.MaxAtoms < unlimitedBudget
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedThen6() {
	{
		__ractx.t1, __ractx.t2 = Rights{},
			fmt.Errorf("invalid grant: MaxAtoms=%d must be -1 (no limit), 0 (no exec"+"), or a positive number",
				__ractx.v0.MaxAtoms)
		panic(_ra3980ddedReturn)
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedIf4() {
	if __ractx._ra3980ddedCond5() {
		__ractx._ra3980ddedThen6()
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedRangeValue8() {
	__ractx.t9 = __ractx.v0.Read
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedCond11() bool {
	return !__ractx.v4
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedIfInit12() {
	_, __ractx.v4 = parsePattern(__ractx.v3)
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedThen13() {
	{
		__ractx.t1, __ractx.t2 = Rights{},
			fmt.Errorf("invalid grant: read path pattern %q is not a valid world-root-relative pattern", __ractx.v3)
		panic(_ra3980ddedReturn)
	}
}
