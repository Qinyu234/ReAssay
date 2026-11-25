package world

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"time"
)

func replaceFile(source, target string) (result1 error) {
	__ractx := &_ra15396d25Ctx{v0: source, v1: target}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra15396d25RecoverReturn(value)
	}()
	defer func() {
		_ra15396d25RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra15396d25Ctx struct {
	v0     string
	v1     string
	t2     error
	v3     error
	v4     os.FileInfo
	v5     error
	v6     time.Time
	defers []func()
}

func (__ractx *_ra15396d25Ctx) _ra15396d25Step1() {
	__ractx.v3 = os.Rename(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Cond3() bool {
	return _raAny(func() bool {
		return __ractx.v3 == nil
	}, func() bool {
		return runtime.GOOS != "windows"
	}, func() bool {
		return !errors.Is(__ractx.v3, fs.ErrPermission)
	})
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Then4() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra15396d25Return)
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25If2() {
	if __ractx._ra15396d25Cond3() {
		__ractx._ra15396d25Then4()
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Cond6() bool {
	return __ractx.v5 == nil && __ractx.v4.Mode().Perm()&0o200 == 0
}
func (__ractx *_ra15396d25Ctx) _ra15396d25IfInit7() {
	__ractx.v4, __ractx.v5 = os.Stat(__ractx.v1)
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Then8() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra15396d25Return)
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25If5() {
	__ractx._ra15396d25IfInit7()
	if __ractx._ra15396d25Cond6() {
		__ractx._ra15396d25Then8()
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Step9() {
	__ractx.v6 = time.Now().Add(time.Second)
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Cond11() bool {
	return time.Now().Before(__ractx.v6)
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Step13() {
	time.Sleep(2 * time.Millisecond)
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Cond15() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra15396d25Ctx) _ra15396d25IfInit16() {
	__ractx.v3 = os.Rename(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Then17() {
	{
		__ractx.t2 = nil
		panic(_ra15396d25Return)
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25If14() {
	__ractx._ra15396d25IfInit16()
	if __ractx._ra15396d25Cond15() {
		__ractx._ra15396d25Then17()
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Cond19() bool {
	return !errors.Is(__ractx.v3, fs.ErrPermission)
}
