package world

import (
	"crypto/sha256"
	"encoding/hex"
)

var emptyDigest = func() string {
	sum := sha256.Sum256(nil)
	return hex.EncodeToString(sum[:])
}()

func (f StateFingerprint) Changed(before StateFingerprint) (result1 []string) {
	__ractx := &_ra7e101d0bCtx{v0: f, v1: before}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra7e101d0bRecoverReturn(value)
	}()
	defer func() {
		_ra7e101d0bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7e101d0bCtx struct {
	v0     StateFingerprint
	v1     StateFingerprint
	t2     []string
	v3     map[string]bool
	v4     string
	v5     string
	v6     string
	v7     bool
	v8     []string
	v9     string
	defers []func()
	t11    map[string]string
	t12    map[string]string
	t13    map[string]bool
}

func (__ractx *_ra7e101d0bCtx) _ra7e101d0bStep1() {
	__ractx.v3 = make(map[string]bool)
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bRangeValue3() {
	__ractx.t11 = __ractx.v0.Paths
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bCond6() bool {
	return __ractx.v1.Paths[__ractx.v4] != __ractx.v5
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bStep8() {
	__ractx.v3[__ractx.v4] = true
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bThen7() {
	__ractx._ra7e101d0bStep8()
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bIf5() {
	if __ractx._ra7e101d0bCond6() {
		__ractx._ra7e101d0bThen7()
	}
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bLoop4() {
	__ractx._ra7e101d0bIf5()
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bRange2() {
	__ractx._ra7e101d0bRangeValue3()
	for __ractx.v4, __ractx.v5 = range __ractx.t11 {
		if _ra7e101d0bRunLoop(1, func() {
			__ractx._ra7e101d0bLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bRangeValue10() {
	__ractx.t12 = __ractx.v1.Paths
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bCond13() bool {
	return !__ractx.v7
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bIfInit14() {
	_, __ractx.v7 = __ractx.v0.Paths[__ractx.v6]
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bStep16() {
	__ractx.v3[__ractx.v6] = true
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bThen15() {
	__ractx._ra7e101d0bStep16()
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bIf12() {
	__ractx._ra7e101d0bIfInit14()
	if __ractx._ra7e101d0bCond13() {
		__ractx._ra7e101d0bThen15()
	}
}
func (__ractx *_ra7e101d0bCtx) _ra7e101d0bLoop11() {
	__ractx._ra7e101d0bIf12()
}
