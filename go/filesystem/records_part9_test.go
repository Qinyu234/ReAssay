package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"reassay/world"
	"strings"
	"testing"
)

func TestRunAtomRollsBackWhenAppendFails(t *testing.T) {
	__ractx := &_ra89381950Ctx{v0: t}
	defer func() {
		value := recover()
		_ra89381950RecoverReturn(value)
	}()
	defer func() {
		_ra89381950RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra89381950Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     error
	v5     Reply
	v6     error
	v7     bool
	v8     error
	defers []func()
}

func (__ractx *_ra89381950Ctx) _ra89381950Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra89381950Ctx) _ra89381950Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra89381950Ctx) _ra89381950IfInit4() {
	__ractx.v4 = os.WriteFile(__ractx.v3.Path(), []byte("not a record\n"), 0o644)
}
func (__ractx *_ra89381950Ctx) _ra89381950Step6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra89381950Ctx) _ra89381950Then5() {
	__ractx._ra89381950Step6()
}
func (__ractx *_ra89381950Ctx) _ra89381950If2() {
	__ractx._ra89381950IfInit4()
	if __ractx._ra89381950Cond3() {
		__ractx._ra89381950Then5()
	}
}
func (__ractx *_ra89381950Ctx) _ra89381950Step7() {
	__ractx.v5 = __ractx.v1.Run(context.Background(), "echo hi > a.txt", "call-rollback")
}
func (__ractx *_ra89381950Ctx) _ra89381950Cond9() bool {
	return __ractx.v5.Err == nil
}
func (__ractx *_ra89381950Ctx) _ra89381950Step11() {
	__ractx.v0.Fatalf("the chain was corrupt but it reported success: %+v", __ractx.v5)
}
func (__ractx *_ra89381950Ctx) _ra89381950Then10() {
	__ractx._ra89381950Step11()
}
func (__ractx *_ra89381950Ctx) _ra89381950If8() {
	if __ractx._ra89381950Cond9() {
		__ractx._ra89381950Then10()
	}
}
func (__ractx *_ra89381950Ctx) _ra89381950Cond13() bool {
	return !strings.Contains(__ractx.v5.Err.Error(), "rolled back")
}
func (__ractx *_ra89381950Ctx) _ra89381950Step15() {
	__ractx.v0.Fatalf("error does not mention rollback: %v", __ractx.v5.Err)
}
func (__ractx *_ra89381950Ctx) _ra89381950Then14() {
	__ractx._ra89381950Step15()
}
func (__ractx *_ra89381950Ctx) _ra89381950If12() {
	if __ractx._ra89381950Cond13() {
		__ractx._ra89381950Then14()
	}
}
func (__ractx *_ra89381950Ctx) _ra89381950Cond17() bool {
	return !os.IsNotExist(__ractx.v6)
}
func (__ractx *_ra89381950Ctx) _ra89381950IfInit18() {
	_, __ractx.v6 = os.Stat(filepath.Join(__ractx.v2.Root(), "a.txt"))
}
func (__ractx *_ra89381950Ctx) _ra89381950Step20() {
	__ractx.v0.Fatalf("a.txt still exists after the append failure (changed but unrecorded): %v", __ractx.v6)
}
