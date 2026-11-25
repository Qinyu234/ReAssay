package bash

import (
	"reassay/world"
	"testing"
)

func stubFingerprints(t *testing.T, digests ...string) *int {
	t.Helper()
	original := takeFingerprint
	t.Cleanup(func() {
		takeFingerprint = original
	})
	calls := 0
	takeFingerprint = func(*world.World) (world.StateFingerprint, error) {
		digest := digests[len(digests)-1]
		if calls < len(digests) {
			digest = digests[calls]
		}
		calls++
		return world.StateFingerprint{Digest: digest}, nil
	}
	return &calls
}
func TestGuardRejectsWhenStateFingerprintChanges(t *testing.T) {
	__ractx := &_ra394ef510Ctx{v0: t}
	defer func() {
		value := recover()
		_ra394ef510RecoverReturn(value)
	}()
	defer func() {
		_ra394ef510RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra394ef510Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     *world.Chain
	v4     error
	v5     int64
	v6     *int
	v7     int
	v8     []world.Pair
	v9     int64
	v10    error
	v11    string
	defers []func()
	t13    []string
}

func (__ractx *_ra394ef510Ctx) _ra394ef510Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then4() {
	__ractx._ra394ef510Step5()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If2() {
	if __ractx._ra394ef510Cond3() {
		__ractx._ra394ef510Then4()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step6() {
	__ractx.v3, __ractx.v2 = world.OpenChain(__ractx.v1.State())
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then9() {
	__ractx._ra394ef510Step10()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If7() {
	if __ractx._ra394ef510Cond8() {
		__ractx._ra394ef510Then9()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra394ef510Ctx) _ra394ef510IfInit13() {
	_, __ractx.v4 = __ractx.v3.Append("echo before", nil)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step15() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then14() {
	__ractx._ra394ef510Step15()
}
