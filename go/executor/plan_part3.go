package executor

import (
	"encoding/json"
	"reassay/perm"
	"reassay/world"
	"strings"
)

func _racede043fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racede043fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func planPathCall(op *Operation, capability perm.Capability, call Call, write bool) (result1 Operation) {
	__ractx := &_ra13f44d29Ctx{v0: op, v1: capability, v2: call, v3: write}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra13f44d29RecoverReturn(value)
	}()
	defer func() {
		_ra13f44d29RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra13f44d29Ctx struct {
	v0 *Operation
	v1 perm.Capability
	v2 Call
	v3 bool
	t4 Operation
	v5 struct {
		Path string "json:\"path\""
	}
	v6     error
	v7     world.Kind
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra13f44d29Ctx) _ra13f44d29Cond2() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29IfInit3() {
	__ractx.v6 = json.Unmarshal([]byte(__ractx.v2.Arguments), &__ractx.v5)
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Then4() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, "cannot read arguments: "+__ractx.v6.Error())
		panic(_ra13f44d29Return)
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29If1() {
	__ractx._ra13f44d29IfInit3()
	if __ractx._ra13f44d29Cond2() {
		__ractx._ra13f44d29Then4()
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Cond6() bool {
	return strings.TrimSpace(__ractx.v5.Path) == ""
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Then7() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, "path is empty")
		panic(_ra13f44d29Return)
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29If5() {
	if __ractx._ra13f44d29Cond6() {
		__ractx._ra13f44d29Then7()
	}
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Cond9() bool {
	return __ractx.v3
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step11() {
	__ractx.v0.Kind = string(perm.KindWrite)
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step12() {
	__ractx.v0.Path = __ractx.v5.Path
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Step13() {
	__ractx.v7 = world.KindRedirect
}
func (__ractx *_ra13f44d29Ctx) _ra13f44d29Cond15() bool {
	return __ractx.v2.Name == "edit"
}
