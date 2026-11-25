package hlc

import (
	"os"
	"path/filepath"
)

func writeFileAtomic(path string, data []byte) (err error) {
	__ractx := &_ra252e6061Ctx{v0: path, v1: data}
	defer func() {
		value := recover()
		err = __ractx.v2
		_ra252e6061RecoverReturn(value)
	}()
	defer func() {
		_ra252e6061RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra252e6061Ctx struct {
	v0     string
	v1     []byte
	v2     error
	v3     string
	v4     *os.File
	v5     string
	v6     *os.File
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_ra252e6061Ctx) _ra252e6061Step1() {
	__ractx.v3 = filepath.Dir(__ractx.v0)
	__ractx.v4, __ractx.v2 = os.CreateTemp(__ractx.v3, "."+filepath.Base(__ractx.v0)+".tmp-*")
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then4() {
	{
		__ractx.v2 = __ractx.v2
		panic(_ra252e6061Return)
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If2() {
	if __ractx._ra252e6061Cond3() {
		__ractx._ra252e6061Then4()
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Step5() {
	__ractx.v5 = __ractx.v4.Name()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Cond7() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra252e6061Ctx) _ra252e6061IfInit8() {
	_, __ractx.v2 = __ractx.v4.Write(__ractx.v1)
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Step10() {
	_ = __ractx.v4.Close()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then9() {
	__ractx._ra252e6061Step10()
	{
		__ractx.v2 = __ractx.v2
		panic(_ra252e6061Return)
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If6() {
	__ractx._ra252e6061IfInit8()
	if __ractx._ra252e6061Cond7() {
		__ractx._ra252e6061Then9()
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Cond12() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra252e6061Ctx) _ra252e6061IfInit13() {
	__ractx.v2 = __ractx.v4.Sync()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Step15() {
	_ = __ractx.v4.Close()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then14() {
	__ractx._ra252e6061Step15()
	{
		__ractx.v2 = __ractx.v2
		panic(_ra252e6061Return)
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If11() {
	__ractx._ra252e6061IfInit13()
	if __ractx._ra252e6061Cond12() {
		__ractx._ra252e6061Then14()
	}
}
