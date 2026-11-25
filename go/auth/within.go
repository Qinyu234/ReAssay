package auth

import "fmt"

func pathsWithin(child, parent []string, kind string) (result1 error) {
	__ractx := &_ra6ea9ed98Ctx{v0: child, v1: parent, v2: kind}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra6ea9ed98RecoverReturn(value)
	}()
	defer func() {
		_ra6ea9ed98RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6ea9ed98Ctx struct {
	v0     []string
	v1     []string
	v2     string
	t3     error
	v4     string
	v5     []string
	v6     bool
	v7     bool
	v8     string
	v9     []string
	v10    bool
	defers []func()
	t12    []string
	t13    []string
}

func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98RangeValue2() {
	__ractx.t12 = __ractx.v0
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Step4() {
	__ractx.v5, __ractx.v6 = parsePattern(__ractx.v4)
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Cond6() bool {
	return !__ractx.v6
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Then7() {
	{
		__ractx.t3 = fmt.Errorf("invalid rights: %s path pattern %q is not a valid world-root-relative pattern",
			__ractx.v2, __ractx.v4)
		panic(_ra6ea9ed98Return)
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98If5() {
	if __ractx._ra6ea9ed98Cond6() {
		__ractx._ra6ea9ed98Then7()
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Step8() {
	__ractx.v7 = false
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98RangeValue10() {
	__ractx.t13 = __ractx.v1
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Step12() {
	__ractx.v9, __ractx.v10 = parsePattern(__ractx.v8)
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Cond14() bool {
	return !__ractx.v10
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Then15() {
	panic(_ra6ea9ed98Loop{id: 2, breakLoop: false})
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98If13() {
	if __ractx._ra6ea9ed98Cond14() {
		__ractx._ra6ea9ed98Then15()
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Cond17() bool {
	return patternCovers(__ractx.v9, __ractx.v5)
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Step19() {
	__ractx.v7 = true
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Then18() {
	__ractx._ra6ea9ed98Step19()
	panic(_ra6ea9ed98Loop{id: 2, breakLoop: true})
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98If16() {
	if __ractx._ra6ea9ed98Cond17() {
		__ractx._ra6ea9ed98Then18()
	}
}
func (__ractx *_ra6ea9ed98Ctx) _ra6ea9ed98Loop11() {
	__ractx._ra6ea9ed98Step12()
	__ractx._ra6ea9ed98If13()
	__ractx._ra6ea9ed98If16()
}
