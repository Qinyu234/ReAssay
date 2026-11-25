package executor

import (
	"encoding/json"
	"fmt"
	"strings"

	"reassay/bash"
	"reassay/perm"
	"reassay/reversibility"
	"reassay/world"
)

func planBashCall(op *Operation, capability perm.Capability, scope perm.Scope, call Call) Operation {
	var args struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
		return denyOperation(*op, "cannot read arguments: "+err.Error())
	}
	if strings.TrimSpace(args.Command) == "" {
		return denyOperation(*op, "command is empty")
	}
	op.Kind = string(perm.KindExecute)
	op.Command = args.Command
	script, err := bash.ParseScript(args.Command)
	if err != nil {
		return denyOperation(*op, "bash parse failed: "+err.Error())
	}
	var effects []world.Op
	for _, atom := range script.Atoms {
		if atom.Write() {
			op.Writes = true
		}
		effects = append(effects, atom.Effects()...)
	}
	applyPlan(op, reversibility.Analyze(effects))
	if scoped := capability.Scope(); op.Writes && scoped.PathPrefix != "" {
		return denyOperation(*op, fmt.Sprintf("bash write path cannot be proven within scope: capability only covers %q", scoped.PathPrefix))
	}
	if err := capability.Allows(perm.KindExecute, scope); err != nil {
		return denyOperation(*op, err.Error())
	}
	if op.Writes {
		if err := capability.Allows(perm.KindWrite, scope); err != nil {
			return denyOperation(*op, err.Error())
		}
	}
	return *op
}
