package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra74eef5acAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra74eef5acAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBashLsRecordsDirRead(t *testing.T) {
	__ractx := &_ra8576bf0Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8576bf0RecoverReturn(value)
	}()
	defer func() {
		_ra8576bf0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8576bf0Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     int
	v4     Reply
	v5     Read
	v6     int
	defers []func()
}

func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, map[string]string{"d/a.txt": "x\n"})
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step2() {
	__ractx.v3 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step3() {
	__ractx.v4 = __ractx.v1.Run(context.Background(), "ls d", "")
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Cond5() bool {
	return __ractx.v4.Err != nil
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step7() {
	__ractx.v0.Fatalf("ls: %v", __ractx.v4.Err)
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Then6() {
	__ractx._ra8576bf0Step7()
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0If4() {
	if __ractx._ra8576bf0Cond5() {
		__ractx._ra8576bf0Then6()
	}
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Cond9() bool {
	return len(__ractx.v4.Reads) != 1
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step11() {
	__ractx.v0.Fatalf("reads = %+v", __ractx.v4.Reads)
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Then10() {
	__ractx._ra8576bf0Step11()
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0If8() {
	if __ractx._ra8576bf0Cond9() {
		__ractx._ra8576bf0Then10()
	}
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step12() {
	__ractx.v5 = __ractx.v4.Reads[0]
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Cond14() bool {
	return _raAny(func() bool {
		return __ractx.v5.Path != "d"
	}, func() bool {
		return !__ractx.v5.Dir
	}, func() bool {
		return __ractx.v5.Digest != ""
	}, func() bool {
		return __ractx.v5.Via != "bash:ls"
	})
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Step16() {
	__ractx.v0.Fatalf("read = %+v", __ractx.v5)
}
func (__ractx *_ra8576bf0Ctx) _ra8576bf0Then15() {
	__ractx._ra8576bf0Step16()
}
