package world

import "testing"

func TestVerifyAcceptsTailTruncation(t *testing.T) {
	__ractx := &_ra8f907e84Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8f907e84RecoverReturn(value)
	}()
	defer func() {
		_ra8f907e84RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8f907e84Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     string
	v5     bool
	v6     []string
	v7     error
	v8     string
	v9     error
	v10    bool
	v11    error
	defers []func()
}

func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then4() {
	__ractx._ra8f907e84Step5()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If2() {
	if __ractx._ra8f907e84Cond3() {
		__ractx._ra8f907e84Then4()
	}
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "b.txt", "b", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "c.txt", "c", "g2")
	__ractx.v4, __ractx.v5, __ractx.v3 = __ractx.v2.HeadHash()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond8() bool {
	return __ractx.v3 != nil || !__ractx.v5
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step10() {
	__ractx.v0.Fatalf("head before truncate: ok=%v err=%v", __ractx.v5, __ractx.v3)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then9() {
	__ractx._ra8f907e84Step10()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If7() {
	if __ractx._ra8f907e84Cond8() {
		__ractx._ra8f907e84Then9()
	}
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step11() {
	__ractx.v6 = chainRawLines(__ractx.v0, __ractx.v2)
	writeChainRaw(__ractx.v0, __ractx.v2, __ractx.v6[:2])
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Cond13() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84IfInit14() {
	__ractx.v7 = __ractx.v2.Verify()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Step16() {
	__ractx.v0.Fatalf("truncated prefix should still be a valid chain: %v", __ractx.v7)
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84Then15() {
	__ractx._ra8f907e84Step16()
}
func (__ractx *_ra8f907e84Ctx) _ra8f907e84If12() {
	__ractx._ra8f907e84IfInit14()
	if __ractx._ra8f907e84Cond13() {
		__ractx._ra8f907e84Then15()
	}
}
