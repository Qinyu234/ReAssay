package filesystem

import (
	"errors"
	"fmt"
	"reassay/bash"
	"reassay/codemode"
)

func (m *Manager) prepareProgram(program *codemode.Program) (result1 *bash.Script,
	result2 []codemode.Stage, result3 error) {
	__ractx := &_ra630508a4Ctx{v0: m, v1: program}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra630508a4RecoverReturn(value)
	}()
	defer func() {
		_ra630508a4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra630508a4Ctx struct {
	v0     *Manager
	v1     *codemode.Program
	t2     *bash.Script
	t3     []codemode.Stage
	t4     error
	v5     *bash.Script
	v6     error
	v7     []codemode.Stage
	defers []func()
}

func (__ractx *_ra630508a4Ctx) _ra630508a4Cond2() bool {
	return __ractx.v1 == nil
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Then3() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, errors.New("filesystem: compiled program is required")
		panic(_ra630508a4Return)
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4If1() {
	if __ractx._ra630508a4Cond2() {
		__ractx._ra630508a4Then3()
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Cond5() bool {
	return __ractx.v1.UserID() != __ractx.v0.mount.Owner
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Then6() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil,
			fmt.Errorf("filesystem: program owner %q does not match mount owner %q", __ractx.v1.UserID(), __ractx.v0.mount.Owner)
		panic(_ra630508a4Return)
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4If4() {
	if __ractx._ra630508a4Cond5() {
		__ractx._ra630508a4Then6()
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Step7() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Parse()
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Then10() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, __ractx.v6
		panic(_ra630508a4Return)
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4If8() {
	if __ractx._ra630508a4Cond9() {
		__ractx._ra630508a4Then10()
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Step11() {
	__ractx.v7 = __ractx.v1.Stages()
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Cond13() bool {
	return len(__ractx.v5.Atoms) != len(__ractx.v7)
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Then14() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, errors.New("filesystem: compiled program provenance is inconsistent")
		panic(_ra630508a4Return)
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4If12() {
	if __ractx._ra630508a4Cond13() {
		__ractx._ra630508a4Then14()
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Cond16() bool {
	return len(__ractx.v5.Atoms) == 0
}
