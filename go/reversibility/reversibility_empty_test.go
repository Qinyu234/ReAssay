package reversibility

import (
	"strings"
	"testing"

	"reassay/world"
)

func TestEmptyPlanIsReversible(t *testing.T) {
	plan := Analyze(nil)
	if plan.Class != Reversible {
		t.Fatalf("empty plan class = %s, want reversible", plan.Class)
	}
	if plan.NeedsCheckpoint {
		t.Fatal("an empty plan should not require a checkpoint")
	}
	if len(plan.Residuals) != 0 {
		t.Fatalf("empty plan residual count = %d, want 0", len(plan.Residuals))
	}
}

func TestUnknownKindIsRefused(t *testing.T) {
	unknown := world.Kind("fs.future")
	if class := ClassOf(unknown); class != Irreversible {
		t.Fatalf("unknown kind class = %s, want irreversible", class)
	}
	plan := Analyze([]world.Op{{Kind: unknown, Path: "src/future"}})
	if plan.Class != Irreversible {
		t.Fatalf("unknown kind plan class = %s, want irreversible", plan.Class)
	}
	if !plan.NeedsCheckpoint {
		t.Fatal("unknown kinds must require a checkpoint")
	}
	if !strings.Contains(plan.Reason, "unknown") {
		t.Fatalf("unknown kind reason = %q, does not mention unknown", plan.Reason)
	}
	if len(plan.Residuals) != 1 || !strings.Contains(plan.Residuals[0], "fs.future") {
		t.Fatalf("unknown kind residuals = %v, do not mention the kind", plan.Residuals)
	}
}
