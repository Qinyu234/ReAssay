package world

import (
	"os"
	"path/filepath"
	"strings"
)

func legacyResolve(w *World, relative string) (result1 string, result2 error) {
	__ractx := &_ra376002a4Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra376002a4RecoverReturn(value)
	}()
	defer func() {
		_ra376002a4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra376002a4Ctx struct {
	v0     *World
	v1     string
	t2     string
	t3     error
	v4     []string
	v5     string
	v6     string
	v7     string
	v8     string
	v9     os.FileInfo
	v10    error
	v11    string
	v12    error
	defers []func()
	t14    []string
	t15    []string
}

func (__ractx *_ra376002a4Ctx) _ra376002a4Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v1 == ""
	}, func() bool {
		return filepath.IsAbs(__ractx.v1)
	}, func() bool {
		return hasVolume(__ractx.v1)
	}, func() bool {
		return strings.HasPrefix(__ractx.v1, "/")
	}, func() bool {
		return strings.HasPrefix(__ractx.v1, `\`)
	})
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Then3() {
	{
		__ractx.t2, __ractx.t3 = "", ErrInvalidPath
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4If1() {
	if __ractx._ra376002a4Cond2() {
		__ractx._ra376002a4Then3()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Step4() {
	__ractx.v4 = strings.FieldsFunc(__ractx.v1, func(r rune) bool {
		return r == '/'
	})
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Cond6() bool {
	return len(__ractx.v4) == 0
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Then7() {
	{
		__ractx.t2, __ractx.t3 = "", ErrInvalidPath
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4If5() {
	if __ractx._ra376002a4Cond6() {
		__ractx._ra376002a4Then7()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4RangeValue9() {
	__ractx.t14 = __ractx.v4
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Cond12() bool {
	return !validSegment(__ractx.v5)
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Then13() {
	{
		__ractx.t2, __ractx.t3 = "", ErrInvalidPath
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4If11() {
	if __ractx._ra376002a4Cond12() {
		__ractx._ra376002a4Then13()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Loop10() {
	__ractx._ra376002a4If11()
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Range8() {
	__ractx._ra376002a4RangeValue9()
	for _, __ractx.v5 = range __ractx.t14 {
		if _ra376002a4RunLoop(1, func() {
			__ractx._ra376002a4Loop10()
		}) {
			return
		}
	}
}
