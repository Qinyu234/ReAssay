package reversibility

import (
	"strings"
	"testing"

	"reassay/world"
)

func TestExternalPlanNeedsCheckpoint(t *testing.T) {
	for _, kind := range []world.Kind{world.KindExtEffect, world.KindExtEffectUndo} {
		t.Run(string(kind), func(t *testing.T) {
			plan := Analyze([]world.Op{{Kind: kind, Path: "remote/main"}})
			if plan.Class != Irreversible {
				t.Fatalf("class = %s, want irreversible", plan.Class)
			}
			if !plan.NeedsCheckpoint {
				t.Fatal("external effects must require a checkpoint")
			}
			if len(plan.Residuals) != 1 {
				t.Fatalf("residual count = %d, want 1", len(plan.Residuals))
			}
			if !strings.Contains(plan.Residuals[0], "remote/main") {
				t.Fatalf("residual %q does not mention the path", plan.Residuals[0])
			}
			if plan.Reason == "" {
				t.Fatal("an irreversible plan must state a reason")
			}
		})
	}
}

func TestRmPlanIsConditional(t *testing.T) {
	for _, kind := range []world.Kind{world.KindRm, world.KindRmUndo, world.KindRmdir} {
		t.Run(string(kind), func(t *testing.T) {
			plan := Analyze([]world.Op{{Kind: kind, Path: "tmp/file"}})
			if plan.Class != Conditional {
				t.Fatalf("class = %s, want conditional", plan.Class)
			}
			if plan.Class == Irreversible {
				t.Fatal("conditionally reversible should not be treated as irreversible")
			}
			if !plan.NeedsCheckpoint {
				t.Fatal("conditionally reversible must require a checkpoint")
			}
			if len(plan.Residuals) != 1 {
				t.Fatalf("residual count = %d, want 1", len(plan.Residuals))
			}
			if !strings.HasPrefix(plan.Residuals[0], "conditional: ") {
				t.Fatalf("residual %q is missing the conditional: prefix", plan.Residuals[0])
			}
			if !strings.Contains(plan.Residuals[0], "tmp/file") {
				t.Fatalf("residual %q does not mention the path", plan.Residuals[0])
			}
			if plan.Reason == "" {
				t.Fatal("a conditionally reversible plan must state a reason")
			}
		})
	}
}
