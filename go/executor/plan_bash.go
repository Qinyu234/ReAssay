package executor

import (
	"encoding/json"
	"reassay/bash"
	"reassay/perm"
	"reassay/world"
	"strings"
)

func planBashCall(op *Operation, capability perm.Capability, scope perm.Scope, call Call) (result1 Operation) {
	__ractx := &_ra15e3049Ctx{v0: op, v1: capability, v2: scope, v3: call}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra15e3049RecoverReturn(value)
	}()
	defer func() {
		_ra15e3049RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra15e3049Ctx struct {
	v0 *Operation
	v1 perm.Capability
	v2 perm.Scope
	v3 Call
	t4 Operation
	v5 struct {
		Command string "json:\"command\""
	}
	v6     error
	v7     *bash.Script
	v8     error
	v9     []world.Op
	v10    bash.Atom
	v11    perm.Scope
	v12    error
	v13    error
	defers []func()
	t15    []bash.Atom
}

func (__ractx *_ra15e3049Ctx) _ra15e3049Cond2() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra15e3049Ctx) _ra15e3049IfInit3() {
	__ractx.v6 = json.Unmarshal([]byte(__ractx.v3.Arguments), &__ractx.v5)
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then4() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, "cannot read arguments: "+__ractx.v6.Error())
		panic(_ra15e3049Return)
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If1() {
	__ractx._ra15e3049IfInit3()
	if __ractx._ra15e3049Cond2() {
		__ractx._ra15e3049Then4()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond6() bool {
	return strings.TrimSpace(__ractx.v5.Command) == ""
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then7() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, "command is empty")
		panic(_ra15e3049Return)
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If5() {
	if __ractx._ra15e3049Cond6() {
		__ractx._ra15e3049Then7()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Step8() {
	__ractx.v0.Kind = string(perm.KindExecute)
	__ractx.v0.Command = __ractx.v5.Command
	__ractx.v7, __ractx.v8 = bash.ParseScript(__ractx.v5.Command)
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond10() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then11() {
	{
		__ractx.t4 = denyOperation(*__ractx.v0, "bash parse failed: "+__ractx.v8.Error())
		panic(_ra15e3049Return)
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If9() {
	if __ractx._ra15e3049Cond10() {
		__ractx._ra15e3049Then11()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049RangeValue13() {
	__ractx.t15 = __ractx.v7.Atoms
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Cond16() bool {
	return __ractx.v10.Write()
}
