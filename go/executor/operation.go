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
	return perm.Grant(perm.Options{
		Scope: perm.Scope{SessionID: sessionID},
		Kinds: []perm.Kind{
			perm.KindRead, perm.KindWrite, perm.KindExecute, perm.KindConfigure, perm.KindDelegate,
		},
		Delegate: true,
		Options: auth.Options{
			Read: []string{"**"}, Write: []string{"**"}, MaxBytes: -1, MaxAtoms: -1,
		},
	})
}

func (e *Executor) plan(capability perm.Capability, sessionID string, call Call) (Operation, error) {
	op := planToolCall(capability, sessionID, call)
	if op.Denied {
		return op, errors.New(op.Reason)
	}
	if op.Reversibility == classIrreversible && !e.allowIrreversible {
		reason := "irreversible operation has no checkpoint and was denied"
		if op.Reason != "" {
			reason += ": " + op.Reason
		}
		op.Denied = true
		op.Reason = reason
		return op, errors.New(reason)
	}
	return op, nil
}
