package executor

import (
	"reassay/auth"
	"reassay/perm"
	"reassay/reversibility"
)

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

func operationScope(capability perm.Capability, sessionID string) perm.Scope {
	scope := perm.Scope{SessionID: sessionID}
	owned := capability.Scope()
	if owned.WorkspaceID != "" {
		scope.WorkspaceID = owned.WorkspaceID
	}
	if owned.ConfigurationID != "" {
		scope.ConfigurationID = owned.ConfigurationID
	}
	return scope
}

func denyOperation(op Operation, reason string) Operation {
	op.Denied = true
	op.Reason = reason
	return op
}

func applyPlan(op *Operation, plan reversibility.Plan) {
	op.Reversibility = plan.Class.String()
	op.NeedsCheckpoint = plan.NeedsCheckpoint
	op.Residuals = append(op.Residuals, plan.Residuals...)
	if plan.Reason != "" {
		op.Reason = plan.Reason
	}
}
