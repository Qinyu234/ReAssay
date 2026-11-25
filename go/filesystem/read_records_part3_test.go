package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra7140ef3eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7140ef3eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBashCatRecordsRead(t *testing.T) {
	__ractx := &_ra70a219e4Ctx{v0: t}
	defer func() {
		value := recover()
		_ra70a219e4RecoverReturn(value)
	}()
	defer func() {
		_ra70a219e4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra70a219e4Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     int
	v4     Reply
	v5     Read
	v6     int
	defers []func()
}

func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, map[string]string{"a.txt": "hello\n"})
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step2() {
	__ractx.v3 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step3() {
	__ractx.v4 = __ractx.v1.Run(context.Background(), "cat a.txt", "call-cat")
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Cond5() bool {
	return __ractx.v4.Err != nil
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step7() {
	__ractx.v0.Fatalf("cat: %v", __ractx.v4.Err)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Then6() {
	__ractx._ra70a219e4Step7()
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4If4() {
	if __ractx._ra70a219e4Cond5() {
		__ractx._ra70a219e4Then6()
	}
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Cond9() bool {
	return len(__ractx.v4.Reads) != 1
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step11() {
	__ractx.v0.Fatalf("reads = %+v", __ractx.v4.Reads)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Then10() {
	__ractx._ra70a219e4Step11()
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4If8() {
	if __ractx._ra70a219e4Cond9() {
		__ractx._ra70a219e4Then10()
	}
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step12() {
	__ractx.v5 = __ractx.v4.Reads[0]
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Cond14() bool {
	return _raAny(func() bool {
		return __ractx.v5.Path != "a.txt"
	}, func() bool {
		return __ractx.v5.Via != "bash:cat"
	}, func() bool {
		return __ractx.v5.Call != "call-cat"
	})
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step16() {
	__ractx.v0.Fatalf("read = %+v", __ractx.v5)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Then15() {
	__ractx._ra70a219e4Step16()
}
