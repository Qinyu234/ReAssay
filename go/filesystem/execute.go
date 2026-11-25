package filesystem

import (
	"context"
	"reassay/bash"
	"reassay/codemode"
	"reassay/world"
	"strings"
	"time"
)

type executeProgramArgs struct {
	ctx    context.Context
	atoms  []bash.Atom
	stages []codemode.Stage
	userID string
	call   string
	start  time.Time
}

func (m *Manager) executeProgram(args executeProgramArgs) (result1 Reply) {
	__ractx := &_ra31ae3622Ctx{v0: m, v1: args.ctx, v2: args.atoms,
		v3: args.stages, v4: args.userID, v5: args.call, v6: args.start}
	defer func() {
		value := recover()
		result1 = __ractx.t7
		_ra31ae3622RecoverReturn(value)
	}()
	defer func() {
		_ra31ae3622RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra31ae3622Ctx struct {
	v0     *Manager
	v1     context.Context
	v2     []bash.Atom
	v3     []codemode.Stage
	v4     string
	v5     string
	v6     time.Time
	t7     Reply
	v8     Reply
	v9     string
	v10    strings.Builder
	v11    bool
	v12    int
	v13    bash.Atom
	v14    error
	v15    Atom
	v16    Provenance
	v17    atomResult
	defers []func()
	t19    []bash.Atom
}

func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step1() {
	__ractx.v8 = Reply{Group: world.NewGroup(), Provenance: make([]Provenance, 0, len(__ractx.v2))}
	__ractx.v9 = __ractx.v0.mount.Start()
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step2() {
	__ractx.v11 = true
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622RangeValue4() {
	__ractx.t19 = __ractx.v2
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Cond7() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622IfInit8() {
	__ractx.v14 = __ractx.v1.Err()
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Then9() {
	{
		__ractx.t7 = failureReply(__ractx.v8, __ractx.v6, __ractx.v14, 1)
		panic(_ra31ae3622Return)
	}
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622If6() {
	__ractx._ra31ae3622IfInit8()
	if __ractx._ra31ae3622Cond7() {
		__ractx._ra31ae3622Then9()
	}
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step10() {
	__ractx.v15, __ractx.v16 = stageDetails(__ractx.v12, __ractx.v3[__ractx.v12], __ractx.v4)
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Cond12() bool {
	return __ractx.v13.Blocked() || shouldSkip(__ractx.v13.Op, __ractx.v11)
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step14() {
	__ractx.v15.Skipped, __ractx.v16.Skipped = true, true
	__ractx.v8.Atoms = append(__ractx.v8.Atoms, __ractx.v15)
	__ractx.v8.Provenance = append(__ractx.v8.Provenance, __ractx.v16)
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Then13() {
	__ractx._ra31ae3622Step14()
	panic(_ra31ae3622Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622If11() {
	if __ractx._ra31ae3622Cond12() {
		__ractx._ra31ae3622Then13()
	}
}
func (__ractx *_ra31ae3622Ctx) _ra31ae3622Step15() {
	__ractx.v17 = __ractx.v0.runAtom(runAtomArgs{ctx: __ractx.v1,
		atom: __ractx.v13, call: __ractx.v5, group: __ractx.v8.Group,
		stage: __ractx.v15.Stage, cwd: __ractx.v9, userID: __ractx.v4})
	__ractx.v17.err = bash.HideHostRootWorld(__ractx.v0.world, __ractx.v17.err)
}
