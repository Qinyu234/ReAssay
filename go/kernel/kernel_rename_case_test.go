package kernel

import (
	"os"
	"path/filepath"
	"reassay/world"
	"testing"
)

func TestRenameFileChangesOnlyCase(t *testing.T) {
	__ractx := &_raa88aa1deCtx{v0: t}
	defer func() {
		value := recover()
		_raa88aa1deRecoverReturn(value)
	}()
	defer func() {
		_raa88aa1deRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa88aa1deCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     string
	v5     bool
	v6     error
	v7     []world.Record
	v8     error
	v9     world.Pair
	defers []func()
}

func (__ractx *_raa88aa1deCtx) _raa88aa1deStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIfInit4() {
	__ractx.v2 = os.WriteFile(filepath.Join(__ractx.v1.World().Root(), "a.txt"), []byte("hello"), 0o644)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen5() {
	__ractx._raa88aa1deStep6()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf2() {
	__ractx._raa88aa1deIfInit4()
	if __ractx._raa88aa1deCond3() {
		__ractx._raa88aa1deThen5()
	}
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIfInit9() {
	_, __ractx.v3 = __ractx.v1.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "A.TXT")
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep11() {
	__ractx.v0.Fatalf("case-only RenameFile: %v", __ractx.v3)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen10() {
	__ractx._raa88aa1deStep11()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf7() {
	__ractx._raa88aa1deIfInit9()
	if __ractx._raa88aa1deCond8() {
		__ractx._raa88aa1deThen10()
	}
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond13() bool {
	return __ractx.v4 != "hello"
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIfInit14() {
	__ractx.v4 = mustRead(__ractx.v0, __ractx.v1, "A.TXT")
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep16() {
	__ractx.v0.Fatalf("content after rename = %q", __ractx.v4)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen15() {
	__ractx._raa88aa1deStep16()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf12() {
	__ractx._raa88aa1deIfInit14()
	if __ractx._raa88aa1deCond13() {
		__ractx._raa88aa1deThen15()
	}
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond18() bool {
	return __ractx.v6 != nil || !__ractx.v5
}
