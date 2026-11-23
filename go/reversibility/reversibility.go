package reversibility

import (
	"fmt"
	"strings"

	"reassay/world"
)

type Class int

const (
	Reversible Class = iota
	Conditional
	Irreversible
)

func (c Class) String() string {
	switch c {
	case Reversible:
		return "reversible"
	case Conditional:
		return "conditional"
	case Irreversible:
		return "irreversible"
	default:
		return "unknown"
	}
}

type Plan struct {
	Class           Class
	NeedsCheckpoint bool
	Residuals       []string
	Reason          string
}

var classTable = map[world.Kind]Class{
	world.KindRedirect:       Reversible,
	world.KindRedirectAppend: Reversible,
	world.KindSedSubst:       Reversible,
	world.KindSedInsert:      Reversible,
	world.KindSedDelete:      Reversible,
	world.KindSedRestore:     Reversible,
	world.KindSplice:         Reversible,
	world.KindSpliceRestore:  Reversible,
	world.KindRm:             Conditional,
	world.KindRmUndo:         Conditional,
	world.KindUnlink:         Reversible,
	world.KindCp:             Reversible,
	world.KindMv:             Reversible,
	world.KindMkdir:          Reversible,
	world.KindRmdir:          Conditional,
	world.KindExtEffect:      Irreversible,
	world.KindExtEffectUndo:  Irreversible,
}

var kindTable = []world.Kind{
	world.KindRedirect, world.KindRedirectAppend,
	world.KindSedSubst, world.KindSedInsert, world.KindSedDelete, world.KindSedRestore,
	world.KindSplice, world.KindSpliceRestore,
	world.KindRm, world.KindRmUndo, world.KindUnlink, world.KindCp, world.KindMv, world.KindMkdir, world.KindRmdir,
	world.KindExtEffect, world.KindExtEffectUndo,
}

func Kinds() []world.Kind {
	kinds := make([]world.Kind, len(kindTable))
	copy(kinds, kindTable)
	return kinds
}

func ClassOf(kind world.Kind) Class {
	if class, ok := classTable[kind]; ok {
		return class
	}
	return Irreversible
}

func Analyze(ops []world.Op) Plan {
	plan := Plan{Class: Reversible}
	var reasons []string
	for _, op := range ops {
		class, reason := classOf(op.Kind)
		if class > plan.Class {
			plan.Class = class
		}
		switch class {
		case Irreversible:
			plan.NeedsCheckpoint = true
			plan.Residuals = append(plan.Residuals, irreversibleResidual(op))
		case Conditional:
			plan.NeedsCheckpoint = true
			plan.Residuals = append(plan.Residuals, conditionalResidual(op))
		}
		if reason != "" && !containsString(reasons, reason) {
			reasons = append(reasons, reason)
		}
	}
	plan.Reason = strings.Join(reasons, "; ")
	return plan
}

func classOf(kind world.Kind) (Class, string) {
	if class, ok := classTable[kind]; ok {
		switch class {
		case Conditional:
			return class, fmt.Sprintf("%s 只能有条件地恢复，需要检查点", kind)
		case Irreversible:
			return class, fmt.Sprintf("%s 发生在世界之外，无法撤销", kind)
		default:
			return class, ""
		}
	}
	return Irreversible, fmt.Sprintf("unknown kind %q 不在可逆性表里，按不可逆处理", kind)
}

func irreversibleResidual(op world.Op) string {
	if op.Path == "" {
		return string(op.Kind)
	}
	return fmt.Sprintf("%s: %s", op.Kind, op.Path)
}

func conditionalResidual(op world.Op) string {
	if op.Path == "" {
		return fmt.Sprintf("conditional: %s", op.Kind)
	}
	return fmt.Sprintf("conditional: %s %s", op.Kind, op.Path)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
