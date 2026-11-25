package reversibility

import (
	"fmt"
	"strings"

	"reassay/world"
)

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
			return class, fmt.Sprintf("%s can only be restored conditionally and requires a checkpoint", kind)
		case Irreversible:
			return class, fmt.Sprintf("%s happens outside the world and cannot be undone", kind)
		default:
			return class, ""
		}
	}
	return Irreversible, fmt.Sprintf("unknown kind %q is not in the reversibility table; treating it as irreversible", kind)
}
