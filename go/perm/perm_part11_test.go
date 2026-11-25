package perm

import (
	"encoding/hex"
	"testing"
)

func _rab9f1a3a2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab9f1a3a2Loop)
	if !_rab9f1a3a2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab9f1a3a2LoopMatches(signal _rab9f1a3a2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab9f1a3a2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab9f1a3a2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestDigestIsStableAndSemantic(t *testing.T) {
	__ractx := &_ra164738baCtx{v0: t}
	defer func() {
		value := recover()
		_ra164738baRecoverReturn(value)
	}()
	defer func() {
		_ra164738baRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra164738baCtx struct {
	v0 *testing.T
	v1 Capability
	v2 Capability
	v3 string
	v4 error
	v5 Options
	v6 string
	v7 Options
	v8 string
	v9 []struct {
		name   string
		mutate func(*Options)
	}
	v10 struct {
		name   string
		mutate func(*Options)
	}
	defers []func()
	t12    []struct {
		name   string
		mutate func(*Options)
	}
}

func (__ractx *_ra164738baCtx) _ra164738baStep1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_ra164738baCtx) _ra164738baStep2() {
	__ractx.v2 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_ra164738baCtx) _ra164738baStep3() {
	__ractx.v3 = __ractx.v1.Digest()
}
func (__ractx *_ra164738baCtx) _ra164738baCond5() bool {
	return len(__ractx.v3) != 64
}
func (__ractx *_ra164738baCtx) _ra164738baStep7() {
	__ractx.v0.Fatalf("digest length = %d, want 64", len(__ractx.v3))
}
func (__ractx *_ra164738baCtx) _ra164738baThen6() {
	__ractx._ra164738baStep7()
}
func (__ractx *_ra164738baCtx) _ra164738baIf4() {
	if __ractx._ra164738baCond5() {
		__ractx._ra164738baThen6()
	}
}
func (__ractx *_ra164738baCtx) _ra164738baCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra164738baCtx) _ra164738baIfInit10() {
	_, __ractx.v4 = hex.DecodeString(__ractx.v3)
}
