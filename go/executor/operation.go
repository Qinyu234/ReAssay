package executor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"reassay/auth"
	"reassay/bash"
	"reassay/perm"
	"reassay/reversibility"
	"reassay/world"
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

func (e *Executor) plan(capability perm.Capability, sessionID string, call Call) (Operation, error) {
	op := planToolCall(capability, sessionID, call)
	if op.Denied {
		return op, errors.New(op.Reason)
	}
	if op.Reversibility == classIrreversible && !e.allowIrreversible {
		reason := "不可逆操作没有检查点，已拒绝"
		if op.Reason != "" {
			reason += "：" + op.Reason
		}
		op.Denied = true
		op.Reason = reason
		return op, errors.New(reason)
	}
	return op, nil
}

func planToolCall(capability perm.Capability, sessionID string, call Call) Operation {
	op := Operation{ID: call.ID, Tool: call.Name}
	scope := operationScope(capability, sessionID)
	switch call.Name {
	case "read":
		var args struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return denyOperation(op, "参数读不出来："+err.Error())
		}
		if strings.TrimSpace(args.Path) == "" {
			return denyOperation(op, "path 是空的")
		}
		op.Kind = string(perm.KindRead)
		op.Path = args.Path
		op.Reversibility = classReversible
		if err := capability.AllowsRead(args.Path); err != nil {
			return denyOperation(op, err.Error())
		}
		return op
	case "write", "edit":
		var args struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return denyOperation(op, "参数读不出来："+err.Error())
		}
		if strings.TrimSpace(args.Path) == "" {
			return denyOperation(op, "path 是空的")
		}
		op.Kind = string(perm.KindWrite)
		op.Path = args.Path
		kind := world.KindRedirect
		if call.Name == "edit" {
			kind = world.KindSplice
		}
		applyPlan(&op, reversibility.Analyze([]world.Op{{Kind: kind, Path: args.Path}}))
		if err := capability.AllowsWrite(args.Path); err != nil {
			return denyOperation(op, err.Error())
		}
		return op
	case "bash":
		var args struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return denyOperation(op, "参数读不出来："+err.Error())
		}
		if strings.TrimSpace(args.Command) == "" {
			return denyOperation(op, "command 是空的")
		}
		op.Kind = string(perm.KindExecute)
		op.Command = args.Command
		script, err := bash.ParseScript(args.Command)
		if err != nil {
			return denyOperation(op, "bash 解析失败："+err.Error())
		}
		var effects []world.Op
		for _, atom := range script.Atoms {
			if atom.Write() {
				op.Writes = true
			}
			effects = append(effects, atom.Effects()...)
		}
		applyPlan(&op, reversibility.Analyze(effects))
		if scoped := capability.Scope(); op.Writes && scoped.PathPrefix != "" {
			return denyOperation(op, fmt.Sprintf("bash 写路径无法在作用域内证明：能力只覆盖 %q", scoped.PathPrefix))
		}
		if err := capability.Allows(perm.KindExecute, scope); err != nil {
			return denyOperation(op, err.Error())
		}
		if op.Writes {
			if err := capability.Allows(perm.KindWrite, scope); err != nil {
				return denyOperation(op, err.Error())
			}
		}
		return op
	case "todo":
		op.Kind = string(perm.KindConfigure)
		op.Reversibility = classReversible
		if err := capability.Allows(perm.KindConfigure, scope); err != nil {
			return denyOperation(op, err.Error())
		}
		return op
	default:
		return denyOperation(op, fmt.Sprintf("没有这个工具：%s", call.Name))
	}
}

func localCapability(sessionID string) (perm.Capability, error) {
	return perm.Grant(perm.Options{
		Scope: perm.Scope{SessionID: sessionID},
		Kinds: []perm.Kind{
			perm.KindRead, perm.KindWrite, perm.KindExecute, perm.KindConfigure, perm.KindDelegate,
		},
		Delegate: true,
		Options: auth.Options{
			Read: []string{"**"}, Write: []string{"**"},
			MaxBytes: -1, MaxAtoms: -1,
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
