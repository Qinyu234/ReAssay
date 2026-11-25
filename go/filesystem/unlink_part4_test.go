package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra2b865875All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2b865875Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRmdirOnRegularFileFails(t *testing.T) {
	__ractx := &_ra7b311780Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7b311780RecoverReturn(value)
	}()
	defer func() {
		_ra7b311780RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7b311780Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     []byte
	v6     error
	v7     []world.Record
	v8     error
	defers []func()
}

func (__ractx *_ra7b311780Ctx) _ra7b311780Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"f.txt": "keep me\n"})
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Step2() {
	__ractx.v4 = __ractx.v1.Run(context.Background(), "rmdir f.txt", "")
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Cond4() bool {
	return __ractx.v4.Err == nil && __ractx.v4.Exit == 0
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Step6() {
	__ractx.v0.Fatal("rmdir succeeded on a regular file")
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Then5() {
	__ractx._ra7b311780Step6()
}
func (__ractx *_ra7b311780Ctx) _ra7b311780If3() {
	if __ractx._ra7b311780Cond4() {
		__ractx._ra7b311780Then5()
	}
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Step7() {
	__ractx.v5, __ractx.v6 = __ractx.v2.ReadBytes("f.txt")
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Step11() {
	__ractx.v0.Fatalf("file was deleted: %v", __ractx.v6)
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Then10() {
	__ractx._ra7b311780Step11()
}
func (__ractx *_ra7b311780Ctx) _ra7b311780If8() {
	if __ractx._ra7b311780Cond9() {
		__ractx._ra7b311780Then10()
	}
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Cond13() bool {
	return string(__ractx.v5) != "keep me\n"
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Step15() {
	__ractx.v0.Fatalf("file was modified: %q", __ractx.v5)
}
func (__ractx *_ra7b311780Ctx) _ra7b311780Then14() {
	__ractx._ra7b311780Step15()
}
