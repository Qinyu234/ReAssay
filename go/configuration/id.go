package configuration

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func (s *Store) newIDLocked() (result1 string, result2 error) {
	__ractx := &_ra2ee7fa02Ctx{v0: s}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra2ee7fa02RecoverReturn(value)
	}()
	defer func() {
		_ra2ee7fa02RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2ee7fa02Ctx struct {
	v0     *Store
	t1     string
	t2     error
	v3     [8]byte
	v4     error
	v5     string
	v6     bool
	defers []func()
}

func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02IfInit5() {
	_, __ractx.v4 = rand.Read(__ractx.v3[:])
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02Then6() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("configuration: generate id: %w", __ractx.v4)
		panic(_ra2ee7fa02Return)
	}
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02If3() {
	__ractx._ra2ee7fa02IfInit5()
	if __ractx._ra2ee7fa02Cond4() {
		__ractx._ra2ee7fa02Then6()
	}
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02Step7() {
	__ractx.v5 = "configuration_" + hex.EncodeToString(__ractx.v3[:])
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02Cond9() bool {
	return !__ractx.v6
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02IfInit10() {
	_, __ractx.v6 = __ractx.v0.configurations[__ractx.v5]
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02Then11() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra2ee7fa02Return)
	}
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02If8() {
	__ractx._ra2ee7fa02IfInit10()
	if __ractx._ra2ee7fa02Cond9() {
		__ractx._ra2ee7fa02Then11()
	}
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02Loop2() {
	{
		__ractx.v3 = *new([8]byte)
	}
	__ractx._ra2ee7fa02If3()
	__ractx._ra2ee7fa02Step7()
	__ractx._ra2ee7fa02If8()
}
func (__ractx *_ra2ee7fa02Ctx) _ra2ee7fa02For1() {
	for {
		if _ra2ee7fa02RunLoop(1, func() {
			__ractx._ra2ee7fa02Loop2()
		}) {
			return
		}
	}
}
func (__ractx *_ra2ee7fa02Ctx) execute() {
	__ractx._ra2ee7fa02For1()
}

var _ra2ee7fa02Return = &struct{}{}

type _ra2ee7fa02Loop struct {
	id        int
	breakLoop bool
}
