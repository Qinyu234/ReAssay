package reversibility

import (
	"reassay/world"
	"testing"
)

func TestTableCoversAllWorldKinds(t *testing.T) {
	__ractx := &_raed1b9193Ctx{v0: t}
	defer func() {
		value := recover()
		_raed1b9193RecoverReturn(value)
	}()
	defer func() {
		_raed1b9193RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raed1b9193Ctx struct {
	v0     *testing.T
	v1     []world.Kind
	v2     []world.Kind
	v3     map[world.Kind]bool
	v4     world.Kind
	v5     world.Kind
	v6     []world.Kind
	v7     []world.Kind
	v8     []world.Kind
	v9     world.Kind
	v10    Class
	v11    world.Kind
	v12    Class
	v13    world.Kind
	v14    Class
	defers []func()
	t16    []world.Kind
	t17    []world.Kind
	t18    []world.Kind
	t19    []world.Kind
	t20    []world.Kind
}

func (__ractx *_raed1b9193Ctx) _raed1b9193Step1() {
	__ractx.v1 = Kinds()
	__ractx.v2 = world.Kinds()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Cond3() bool {
	return len(__ractx.v1) != 17
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step5() {
	__ractx.v0.Fatalf("reversibility table has %d entries, want 17", len(__ractx.v1))
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Then4() {
	__ractx._raed1b9193Step5()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193If2() {
	if __ractx._raed1b9193Cond3() {
		__ractx._raed1b9193Then4()
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Cond7() bool {
	return len(__ractx.v1) != len(__ractx.v2)
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step9() {
	__ractx.v0.Fatalf("reversibility table has %d entries, world vocabulary has %d", len(__ractx.v1), len(__ractx.v2))
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Then8() {
	__ractx._raed1b9193Step9()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193If6() {
	if __ractx._raed1b9193Cond7() {
		__ractx._raed1b9193Then8()
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step10() {
	__ractx.v3 = make(map[world.Kind]bool, len(__ractx.v1))
}
func (__ractx *_raed1b9193Ctx) _raed1b9193RangeValue12() {
	__ractx.t16 = __ractx.v1
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Cond15() bool {
	return __ractx.v3[__ractx.v4]
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step17() {
	__ractx.v0.Fatalf("%s appears twice in the reversibility table", __ractx.v4)
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Then16() {
	__ractx._raed1b9193Step17()
}
func (__ractx *_raed1b9193Ctx) _raed1b9193If14() {
	if __ractx._raed1b9193Cond15() {
		__ractx._raed1b9193Then16()
	}
}
func (__ractx *_raed1b9193Ctx) _raed1b9193Step18() {
	__ractx.v3[__ractx.v4] = true
}
