package world

import (
	"testing"
	"time"
)

func captureAtScale(t *testing.T, count int) {
	__ractx := &_ra18184b92Ctx{v0: t, v1: count}
	defer func() {
		value := recover()
		_ra18184b92RecoverReturn(value)
	}()
	defer func() {
		_ra18184b92RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra18184b92Ctx struct {
	v0     *testing.T
	v1     int
	v2     []byte
	v3     *World
	v4     error
	v5     *Snapshot
	v6     error
	v7     *World
	v8     time.Time
	v9     *Snapshot
	v10    time.Duration
	v11    int
	v12    int64
	v13    int64
	defers []func()
}

func (__ractx *_ra18184b92Ctx) _ra18184b92Step1() {
	__ractx.v0.Helper()
	__ractx.v2 = []byte("bytes shared with the single-file world\n")
	__ractx.v3 = tempWorld(__ractx.v0)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra18184b92Ctx) _ra18184b92IfInit4() {
	__ractx.v4 = __ractx.v3.WriteBytes("shared.txt", __ractx.v2)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Then5() {
	__ractx._ra18184b92Step6()
}
func (__ractx *_ra18184b92Ctx) _ra18184b92If2() {
	__ractx._ra18184b92IfInit4()
	if __ractx._ra18184b92Cond3() {
		__ractx._ra18184b92Then5()
	}
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step7() {
	__ractx.v5, __ractx.v6 = __ractx.v3.Capture()
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step11() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Then10() {
	__ractx._ra18184b92Step11()
}
func (__ractx *_ra18184b92Ctx) _ra18184b92If8() {
	if __ractx._ra18184b92Cond9() {
		__ractx._ra18184b92Then10()
	}
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step12() {
	__ractx.v7 = tempWorld(__ractx.v0)
	buildScaleWorld(__ractx.v0, __ractx.v7, __ractx.v1, __ractx.v2)
	__ractx.v0.Cleanup(func() {
		if err := removeParallel(__ractx.v7.Root()); err != nil {
			__ractx.v0.Logf("parallel cleanup of the scale world failed (left for TempDir to remove): %v", err)
		}
	})
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step13() {
	__ractx.v8 = time.Now()
}
func (__ractx *_ra18184b92Ctx) _ra18184b92Step14() {
	__ractx.v9, __ractx.v6 = __ractx.v7.Capture()
	__ractx.v10 = time.Since(__ractx.v8)
}
