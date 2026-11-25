package executor

import (
	"errors"
	"reassay/auth"
	"reassay/perm"
)

const (
	classReversible   = "reversible"
	classIrreversible = "irreversible"
)

type Operation struct {
	ID              string
	Kind            string
	Tool            string
	Path            string
	Command         string
	Writes          bool
	Reversibility   string
	NeedsCheckpoint bool
	Residuals       []string
	Reason          string
	Denied          bool
	TraceID         string `json:"trace_id,omitempty"`
	SpanID          string `json:"span_id,omitempty"`
}
type Call struct {
	ID        string
	Name      string
	Arguments string
}

func localCapability(sessionID string) (perm.Capability, error) {
	return perm.Grant(perm.Options{Scope: perm.Scope{SessionID: sessionID},
		Kinds: []perm.Kind{perm.KindRead, perm.KindWrite, perm.KindExecute,
			perm.KindConfigure, perm.KindDelegate}, Delegate: true,
		Options: auth.Options{Read: []string{"**"}, Write: []string{"**"}, MaxBytes: -1, MaxAtoms: -1}})
}
func (e *Executor) plan(capability perm.Capability, sessionID string, call Call) (result1 Operation, result2 error) {
	__ractx := &_rac47696b3Ctx{v0: e, v1: capability, v2: sessionID, v3: call}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_rac47696b3RecoverReturn(value)
	}()
	defer func() {
		_rac47696b3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac47696b3Ctx struct {
	v0     *Executor
	v1     perm.Capability
	v2     string
	v3     Call
	t4     Operation
	t5     error
	v6     Operation
	v7     string
	defers []func()
}

func (__ractx *_rac47696b3Ctx) _rac47696b3Step1() {
	__ractx.v6 = planToolCall(__ractx.v1, __ractx.v2, __ractx.v3)
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Cond3() bool {
	return __ractx.v6.Denied
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Then4() {
	{
		__ractx.t4, __ractx.t5 = __ractx.v6, errors.New(__ractx.v6.Reason)
		panic(_rac47696b3Return)
	}
}
func (__ractx *_rac47696b3Ctx) _rac47696b3If2() {
	if __ractx._rac47696b3Cond3() {
		__ractx._rac47696b3Then4()
	}
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Cond6() bool {
	return __ractx.v6.Reversibility == classIrreversible && !__ractx.v0.allowIrreversible
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Step8() {
	__ractx.v7 = "irreversible operation has no checkpoint and was denied"
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Cond10() bool {
	return __ractx.v6.Reason != ""
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Step12() {
	__ractx.v7 += ": " + __ractx.v6.Reason
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Then11() {
	__ractx._rac47696b3Step12()
}
