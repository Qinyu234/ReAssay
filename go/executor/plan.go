package executor

import (
	"encoding/json"
	"fmt"
	"strings"

	"reassay/perm"
	"reassay/reversibility"
	"reassay/world"
)

func planToolCall(capability perm.Capability, sessionID string, call Call) Operation {
	op := Operation{ID: call.ID, Tool: call.Name}
	scope := operationScope(capability, sessionID)
	switch call.Name {
	case "read":
		return planPathCall(&op, capability, call, false)
	case "write", "edit":
		return planPathCall(&op, capability, call, true)
	case "bash":
		return planBashCall(&op, capability, scope, call)
	case "todo":
		op.Kind = string(perm.KindConfigure)
		op.Reversibility = classReversible
		if err := capability.Allows(perm.KindConfigure, scope); err != nil {
			return denyOperation(op, err.Error())
		}
		return op
	default:
		return denyOperation(op, fmt.Sprintf("unknown tool: %s", call.Name))
	}
}

func planPathCall(op *Operation, capability perm.Capability, call Call, write bool) Operation {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
		return denyOperation(*op, "cannot read arguments: "+err.Error())
	}
	if strings.TrimSpace(args.Path) == "" {
		return denyOperation(*op, "path is empty")
	}
	if write {
		op.Kind = string(perm.KindWrite)
		op.Path = args.Path
		kind := world.KindRedirect
		if call.Name == "edit" {
			kind = world.KindSplice
		}
		applyPlan(op, reversibility.Analyze([]world.Op{{Kind: kind, Path: args.Path}}))
		if err := capability.AllowsWrite(args.Path); err != nil {
			return denyOperation(*op, err.Error())
		}
		return *op
	}
	op.Kind = string(perm.KindRead)
	op.Path = args.Path
	op.Reversibility = classReversible
	if err := capability.AllowsRead(args.Path); err != nil {
		return denyOperation(*op, err.Error())
	}
	return *op
}
