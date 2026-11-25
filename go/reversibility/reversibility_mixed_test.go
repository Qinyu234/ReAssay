package reversibility

import (
	"strings"
	"testing"

	"reassay/world"
)

func TestMixedPlanUsesWorstCase(t *testing.T) {
	conditionalPlan := Analyze([]world.Op{
		{Kind: world.KindRedirect, Path: "src/main.go"},
		{Kind: world.KindRm, Path: "tmp/file"},
	})
	if conditionalPlan.Class != Conditional {
		t.Fatalf("class of mixed reversible and conditionally reversible = %s, want conditional", conditionalPlan.Class)
	}
	if !conditionalPlan.NeedsCheckpoint {
		t.Fatal("plans containing conditionally reversible operations must require a checkpoint")
	}
	if len(conditionalPlan.Residuals) != 1 {
		t.Fatalf("conditionally reversible residual count = %d, want 1", len(conditionalPlan.Residuals))
	}

	mixed := Analyze([]world.Op{
		{Kind: world.KindRedirect, Path: "src/main.go"},
		{Kind: world.KindRm, Path: "tmp/file"},
		{Kind: world.KindExtEffect, Path: "git/main"},
		{Kind: world.KindExtEffect, Path: "docker/image"},
	})
	if mixed.Class != Irreversible {
		t.Fatalf("class with external effects = %s, want irreversible", mixed.Class)
	}
	if !mixed.NeedsCheckpoint {
		t.Fatal("plans containing external effects must require a checkpoint")
	}
	if len(mixed.Residuals) != 3 {
		t.Fatalf("residual count = %d, want 3 (1 conditional + 2 external paths)", len(mixed.Residuals))
	}
	externalSeen := 0
	for _, residual := range mixed.Residuals {
		if strings.HasPrefix(residual, "conditional: ") {
			continue
		}
		externalSeen++
		if !strings.Contains(residual, "git/main") && !strings.Contains(residual, "docker/image") {
			t.Fatalf("external residual %q does not mention the path", residual)
		}
	}
	if externalSeen != 2 {
		t.Fatalf("external residual count = %d, want 2", externalSeen)
	}

	reversibleOnly := Analyze([]world.Op{
		{Kind: world.KindCp, Path: "src/a", Dst: "src/b"},
		{Kind: world.KindMkdir, Path: "src/new"},
	})
	assertReversiblePlan(t, reversibleOnly)
}
