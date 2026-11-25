package world

import (
	"bytes"
	"errors"
)

func locateSplice(prior, post []byte, off, hint uint64) (result1 int, result2 error) {
	__ractx := &_rad4de0eafCtx{v0: prior, v1: post, v2: off, v3: hint}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_rad4de0eafRecoverReturn(value)
	}()
	defer func() {
		_rad4de0eafRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad4de0eafCtx struct {
	v0     []byte
	v1     []byte
	v2     uint64
	v3     uint64
	t4     int
	t5     error
	v6     []int
	v7     int
	v8     int
	v9     int
	defers []func()
	t11    int
	t12    []int
	t13    []int
}

func (__ractx *_rad4de0eafCtx) _rad4de0eafCond2() bool {
	return len(__ractx.v1) == 0
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafThen3() {
	{
		__ractx.t4, __ractx.t5 = 0, errors.New("this restore has no locatable bytes")
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafIf1() {
	if __ractx._rad4de0eafCond2() {
		__ractx._rad4de0eafThen3()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCond5() bool {
	return _raAll(func() bool {
		return __ractx.v2 <= uint64(len(__ractx.v0))
	}, func() bool {
		return len(__ractx.v1) <=
			len(__ractx.v0)-int(__ractx.v2)
	}, func() bool {
		return bytes.Equal(__ractx.v0[int(__ractx.v2):int(__ractx.v2)+len(__ractx.v1)], __ractx.v1)
	})
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafThen6() {
	{
		__ractx.t4, __ractx.t5 = int(__ractx.v2), nil
		panic(_rad4de0eafReturn)
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafIf4() {
	if __ractx._rad4de0eafCond5() {
		__ractx._rad4de0eafThen6()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafInit8() {
	__ractx.v7 = 0
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCond9() bool {
	return __ractx.v7+len(__ractx.v1) <= len(__ractx.v0)
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafCond12() bool {
	return bytes.Equal(__ractx.v0[__ractx.v7:__ractx.v7+len(__ractx.v1)], __ractx.v1)
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafStep14() {
	__ractx.v6 = append(__ractx.v6, __ractx.v7)
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafThen13() {
	__ractx._rad4de0eafStep14()
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafIf11() {
	if __ractx._rad4de0eafCond12() {
		__ractx._rad4de0eafThen13()
	}
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafLoop10() {
	__ractx._rad4de0eafIf11()
}
func (__ractx *_rad4de0eafCtx) _rad4de0eafPost15() {
	__ractx.v7++
}
