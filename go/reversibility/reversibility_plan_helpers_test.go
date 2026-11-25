package reversibility

import "testing"

func assertReversiblePlan(t *testing.T, plan Plan) {
	t.Helper()
	if plan.Class != Reversible {
		t.Fatalf("purely reversible plan class = %s, want reversible", plan.Class)
	}
	if plan.NeedsCheckpoint {
		t.Fatal("a purely reversible plan should not require a checkpoint")
	}
	if len(plan.Residuals) != 0 {
		t.Fatalf("purely reversible plan residual count = %d, want 0", len(plan.Residuals))
	}
	if plan.Reason != "" {
		t.Fatalf("purely reversible plan reason = %q, want empty", plan.Reason)
	}
}
