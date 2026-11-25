package world

import (
	"path/filepath"
	"strings"
)

func (w *World) resolveRenameTarget(relative string) (result1 string, result2 error) {
	__ractx := &_ra9c58f380Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra9c58f380RecoverReturn(value)
	}()
	defer func() {
		_ra9c58f380RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9c58f380Ctx struct {
	v0     *World
	v1     string
	t2     string
	t3     error
	v4     string
	v5     string
	v6     int
	v7     string
	v8     string
	v9     error
	defers []func()
}

func (__ractx *_ra9c58f380Ctx) _ra9c58f380Cond2() bool {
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
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Then3() {
	{
		__ractx.t2, __ractx.t3 = "", ErrInvalidPath
		panic(_ra9c58f380Return)
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380If1() {
	if __ractx._ra9c58f380Cond2() {
		__ractx._ra9c58f380Then3()
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Step4() {
	__ractx.v4, __ractx.v5 = "", __ractx.v1
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Cond6() bool {
	return __ractx.v6 >= 0
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380IfInit7() {
	__ractx.v6 = strings.LastIndex(__ractx.v1, "/")
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Step9() {
	__ractx.v4, __ractx.v5 = __ractx.v1[:__ractx.v6], __ractx.v1[__ractx.v6+1:]
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Then8() {
	__ractx._ra9c58f380Step9()
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380If5() {
	__ractx._ra9c58f380IfInit7()
	if __ractx._ra9c58f380Cond6() {
		__ractx._ra9c58f380Then8()
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Cond11() bool {
	return !validSegment(__ractx.v5)
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Then12() {
	{
		__ractx.t2, __ractx.t3 = "", ErrInvalidPath
		panic(_ra9c58f380Return)
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380If10() {
	if __ractx._ra9c58f380Cond11() {
		__ractx._ra9c58f380Then12()
	}
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Step13() {
	__ractx.v7 = __ractx.v0.root
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Cond15() bool {
	return __ractx.v4 != ""
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Step17() {
	__ractx.v8, __ractx.v9 = __ractx.v0.resolve(__ractx.v4, false)
}
func (__ractx *_ra9c58f380Ctx) _ra9c58f380Cond19() bool {
	return __ractx.v9 != nil
}
