package auth

import "fmt"

func (r Rights) AllowsRead(path string) (result1 error) {
	__ractx := &_ra757b6795Ctx{v0: r, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra757b6795RecoverReturn(value)
	}()
	defer func() {
		_ra757b6795RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra757b6795Ctx struct {
	v0     Rights
	v1     string
	t2     error
	v3     []string
	v4     error
	v5     string
	v6     []string
	v7     bool
	defers []func()
	t9     []string
}

func (__ractx *_ra757b6795Ctx) _ra757b6795Cond2() bool {
	return len(__ractx.v0.read) == 0
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Then3() {
	{
		__ractx.t2 = fmt.Errorf("read denied for %q: this session has no read rights", __ractx.v1)
		panic(_ra757b6795Return)
	}
}
func (__ractx *_ra757b6795Ctx) _ra757b6795If1() {
	if __ractx._ra757b6795Cond2() {
		__ractx._ra757b6795Then3()
	}
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Step4() {
	__ractx.v3, __ractx.v4 = parsePath(__ractx.v1)
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Then7() {
	{
		__ractx.t2 = fmt.Errorf("read denied for %q: %v", __ractx.v1, __ractx.v4)
		panic(_ra757b6795Return)
	}
}
func (__ractx *_ra757b6795Ctx) _ra757b6795If5() {
	if __ractx._ra757b6795Cond6() {
		__ractx._ra757b6795Then7()
	}
}
func (__ractx *_ra757b6795Ctx) _ra757b6795RangeValue9() {
	__ractx.t9 = __ractx.v0.read
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Step11() {
	__ractx.v6, __ractx.v7 = parsePattern(__ractx.v5)
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Cond13() bool {
	return !__ractx.v7
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Then14() {
	panic(_ra757b6795Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra757b6795Ctx) _ra757b6795If12() {
	if __ractx._ra757b6795Cond13() {
		__ractx._ra757b6795Then14()
	}
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Cond16() bool {
	return matchesPattern(__ractx.v3, __ractx.v6)
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Then17() {
	{
		__ractx.t2 = nil
		panic(_ra757b6795Return)
	}
}
func (__ractx *_ra757b6795Ctx) _ra757b6795If15() {
	if __ractx._ra757b6795Cond16() {
		__ractx._ra757b6795Then17()
	}
}
