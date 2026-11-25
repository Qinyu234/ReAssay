package persona

import (
	"os"
	"testing"
)

func _ra79b106a1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra79b106a1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestReloadKeepsOldStateOnBrokenFile(t *testing.T) {
	__ractx := &_ra2b2a2c15Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2b2a2c15RecoverReturn(value)
	}()
	defer func() {
		_ra2b2a2c15RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2b2a2c15Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     string
	v3     error
	v4     error
	v5     Persona
	v6     error
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step1() {
	__ractx.v1, __ractx.v2 = openCatalog(__ractx.v0)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15IfInit4() {
	__ractx.v3 = os.WriteFile(__ractx.v2, []byte("{broken"), 0o600)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step6() {
	__ractx.v0.Fatalf("write corrupt file: %v", __ractx.v3)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then5() {
	__ractx._ra2b2a2c15Step6()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If2() {
	__ractx._ra2b2a2c15IfInit4()
	if __ractx._ra2b2a2c15Cond3() {
		__ractx._ra2b2a2c15Then5()
	}
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond8() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15IfInit9() {
	__ractx.v4 = __ractx.v1.Reload()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step11() {
	__ractx.v0.Fatal("reloading a corrupt file should report an error")
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then10() {
	__ractx._ra2b2a2c15Step11()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If7() {
	__ractx._ra2b2a2c15IfInit9()
	if __ractx._ra2b2a2c15Cond8() {
		__ractx._ra2b2a2c15Then10()
	}
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step12() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Persona("general", 0)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step16() {
	__ractx.v0.Fatalf("reload failed and the old data is unusable: %v", __ractx.v6)
}
