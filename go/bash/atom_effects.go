package bash

import "reassay/world"

var effectReadOnlyVerbs = map[string]map[string]bool{"git": {"status": true,
	"log": true, "diff": true, "rev-parse": true, "show": true,
	"ls-files": true, "ls-tree": true}, "docker": {"ps": true,
	"images": true, "inspect": true, "logs": true, "version": true,
	"info": true, "top": true, "port": true, "ls": true,
	"list": true, "status": true, "get": true, "describe": true,
	"explain": true, "api-resources": true, "template": true}, "net": {}}
var effectFlagsWithValue = map[string]bool{"-C": true,
	"-c": true, "--git-dir": true, "--work-tree": true,
	"--context": true, "-H": true, "--host": true, "--config": true, "--namespace": true, "-n": true, "--kubeconfig": true}

func (a Atom) Effects() (result1 []world.Op) {
	__ractx := &_raa820e406Ctx{v0: a}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa820e406RecoverReturn(value)
	}()
	defer func() {
		_raa820e406RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa820e406Ctx struct {
	v0     Atom
	t1     []world.Op
	v2     world.Kind
	defers []func()
	t4     stepKind
}

func (__ractx *_raa820e406Ctx) _raa820e406Cond2() bool {
	return __ractx.v0.External != nil
}
func (__ractx *_raa820e406Ctx) _raa820e406Then3() {
	{
		__ractx.t1 = externalEffects(__ractx.v0.Text, __ractx.v0.External)
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406If1() {
	if __ractx._raa820e406Cond2() {
		__ractx._raa820e406Then3()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Cond5() bool {
	return __ractx.v0.Step == nil
}
func (__ractx *_raa820e406Ctx) _raa820e406Then6() {
	{
		__ractx.t1 = nil
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406If4() {
	if __ractx._raa820e406Cond5() {
		__ractx._raa820e406Then6()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case8() bool {
	return __ractx.t4 == stepTouch
}
func (__ractx *_raa820e406Ctx) _raa820e406CaseBody9() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindRedirect, Path: __ractx.v0.Step.path}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case10() bool {
	return __ractx.t4 == stepCp
}
func (__ractx *_raa820e406Ctx) _raa820e406CaseBody11() {
	{
		__ractx.t1 = []world.Op{{Kind: world.KindCp, Src: __ractx.v0.Step.src, Dst: __ractx.v0.Step.dst}}
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case12() bool {
	return __ractx.t4 == stepMv
}
