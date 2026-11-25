package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func TestWriteCreatesAndUndoRemoves(t *testing.T) {
	__ractx := &_raa16f41a8Ctx{v0: t}
	defer func() {
		value := recover()
		_raa16f41a8RecoverReturn(value)
	}()
	defer func() {
		_raa16f41a8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa16f41a8Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     error
	v7     []world.Record
	v8     error
	v9     error
	v10    bool
	defers []func()
}

func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
	__ractx.v4 = __ractx.v1.Write(context.Background(), "a.txt", "hello", "")
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond3() bool {
	return __ractx.v4.Err != nil
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step5() {
	__ractx.v0.Fatalf("write: %v", __ractx.v4.Err)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then4() {
	__ractx._raa16f41a8Step5()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If2() {
	if __ractx._raa16f41a8Cond3() {
		__ractx._raa16f41a8Then4()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond7() bool {
	return __ractx.v4.Output != "wrote 5 bytes to a.txt"
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step9() {
	__ractx.v0.Fatalf("output = %q", __ractx.v4.Output)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then8() {
	__ractx._raa16f41a8Step9()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If6() {
	if __ractx._raa16f41a8Cond7() {
		__ractx._raa16f41a8Then8()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond11() bool {
	return _raAny(func() bool {
		return __ractx.v4.Seq != 1
	}, func() bool {
		return __ractx.v4.Group == ""
	}, func() bool {
		return len(__ractx.v4.Atoms) != 1
	})
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step13() {
	__ractx.v0.Fatalf("chain pointer was not filled: seq=%d group=%q atoms=%+v",
		__ractx.v4.Seq, __ractx.v4.Group, __ractx.v4.Atoms)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then12() {
	__ractx._raa16f41a8Step13()
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8If10() {
	if __ractx._raa16f41a8Cond11() {
		__ractx._raa16f41a8Then12()
	}
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Cond15() bool {
	return __ractx.v6 != nil || __ractx.v5 != "hello"
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8IfInit16() {
	__ractx.v5, __ractx.v6 = __ractx.v2.Read("a.txt")
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Step18() {
	__ractx.v0.Fatalf("content = %q, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_raa16f41a8Ctx) _raa16f41a8Then17() {
	__ractx._raa16f41a8Step18()
}
