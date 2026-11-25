package filesystem

import (
	"context"
	"testing"
)

func _rad2595819LoopMatches(signal _rad2595819Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad2595819All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad2595819Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReadDigestChangesAfterWrite(t *testing.T) {
	__ractx := &_ra74eef5acCtx{v0: t}
	defer func() {
		value := recover()
		_ra74eef5acRecoverReturn(value)
	}()
	defer func() {
		_ra74eef5acRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra74eef5acCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     Reply
	v3     Reply
	v4     Reply
	defers []func()
}

func (__ractx *_ra74eef5acCtx) _ra74eef5acStep1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, map[string]string{"a.txt": "old\n"})
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep2() {
	__ractx.v2 = __ractx.v1.Read("a.txt", 0, 0)
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acCond4() bool {
	return __ractx.v2.Err != nil || len(__ractx.v2.Reads) != 1
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep6() {
	__ractx.v0.Fatalf("first read: %+v", __ractx.v2)
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acThen5() {
	__ractx._ra74eef5acStep6()
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acIf3() {
	if __ractx._ra74eef5acCond4() {
		__ractx._ra74eef5acThen5()
	}
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acCond8() bool {
	return __ractx.v3.Err != nil
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acIfInit9() {
	__ractx.v3 = __ractx.v1.Write(context.Background(), "a.txt", "new\n", "call-write")
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep11() {
	__ractx.v0.Fatalf("write: %v", __ractx.v3.Err)
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acThen10() {
	__ractx._ra74eef5acStep11()
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acIf7() {
	__ractx._ra74eef5acIfInit9()
	if __ractx._ra74eef5acCond8() {
		__ractx._ra74eef5acThen10()
	}
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep12() {
	__ractx.v4 = __ractx.v1.Read("a.txt", 0, 0)
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acCond14() bool {
	return __ractx.v4.Err != nil || len(__ractx.v4.Reads) != 1
}
func (__ractx *_ra74eef5acCtx) _ra74eef5acStep16() {
	__ractx.v0.Fatalf("second read: %+v", __ractx.v4)
}
