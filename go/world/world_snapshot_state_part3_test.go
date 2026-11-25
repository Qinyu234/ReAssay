package world

import "testing"

func TestObjectsDedupe(t *testing.T) {
	__ractx := &_ra84f3c8baCtx{v0: t}
	defer func() {
		value := recover()
		_ra84f3c8baRecoverReturn(value)
	}()
	defer func() {
		_ra84f3c8baRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra84f3c8baCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     error
	v4     string
	v5     []byte
	v6     bool
	defers []func()
}

func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = __ractx.v1.objects.put([]byte("same"))
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baThen4() {
	__ractx._ra84f3c8baStep5()
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baIf2() {
	if __ractx._ra84f3c8baCond3() {
		__ractx._ra84f3c8baThen4()
	}
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep6() {
	__ractx.v4, __ractx.v3 = __ractx.v1.objects.put([]byte("same"))
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baThen9() {
	__ractx._ra84f3c8baStep10()
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baIf7() {
	if __ractx._ra84f3c8baCond8() {
		__ractx._ra84f3c8baThen9()
	}
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baCond12() bool {
	return __ractx.v2 != __ractx.v4
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep14() {
	__ractx.v0.Fatalf("digests differ: %s %s", __ractx.v2, __ractx.v4)
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baThen13() {
	__ractx._ra84f3c8baStep14()
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baIf11() {
	if __ractx._ra84f3c8baCond12() {
		__ractx._ra84f3c8baThen13()
	}
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep15() {
	__ractx.v5, __ractx.v6, __ractx.v3 = __ractx.v1.objects.get(__ractx.v2)
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baCond17() bool {
	return _raAny(func() bool {
		return __ractx.v3 != nil
	}, func() bool {
		return !__ractx.v6
	}, func() bool {
		return string(__ractx.v5) != "same"
	})
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baStep19() {
	__ractx.v0.Fatalf("get = %q %v %v", __ractx.v5, __ractx.v6, __ractx.v3)
}
func (__ractx *_ra84f3c8baCtx) _ra84f3c8baThen18() {
	__ractx._ra84f3c8baStep19()
}
