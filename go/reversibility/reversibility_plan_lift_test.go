package reversibility

import (
	"strings"
	"testing"

	"reassay/world"
)

type reassayLitf707335cCapture struct {
	v0 world.Kind
	v1 *testing.T
}

func (c *reassayLitf707335cCapture) reassayLitf707335c(t *testing.T) {
	plan := Analyze([]world.Op{{Kind: c.v0, Path: "remote/main"}})
	if plan.Class != Irreversible {
		c.v1.
			Fatalf("class = %s, want irreversible", plan.Class)
	}
	if !plan.NeedsCheckpoint {
		c.v1.
			Fatal("external effects must require a checkpoint")
	}
	if len(plan.Residuals) != 1 {
		c.v1.
			Fatalf("residual count = %d, want 1", len(plan.Residuals))
	}
	if !strings.Contains(plan.Residuals[0], "remote/main") {
		c.v1.
			Fatalf("residual %q does not mention the path", plan.Residuals[0])
	}
	if plan.Reason == "" {
		c.v1.
			Fatal("an irreversible plan must state a reason")
	}
}

type reassayLitdc70eaeaCapture struct {
	v0 world.Kind
	v1 *testing.T
}

func (c *reassayLitdc70eaeaCapture) reassayLitdc70eaea(t *testing.T) {
	plan := Analyze([]world.Op{{Kind: c.v0, Path: "tmp/file"}})
	if plan.Class != Conditional {
		c.v1.
			Fatalf("class = %s, want conditional", plan.Class)
	}
	if plan.Class == Irreversible {
		c.v1.
			Fatal("conditionally reversible should not be treated as irreversible")
	}
	if !plan.NeedsCheckpoint {
		c.v1.
			Fatal("conditionally reversible must require a checkpoint")
	}
	if len(plan.Residuals) != 1 {
		c.v1.
			Fatalf("residual count = %d, want 1", len(plan.Residuals))
	}
	if !strings.HasPrefix(plan.Residuals[0], "conditional: ") {
		c.v1.
			Fatalf("residual %q is missing the conditional: prefix", plan.Residuals[0])
	}
	if !strings.Contains(plan.Residuals[0], "tmp/file") {
		c.v1.
			Fatalf("residual %q does not mention the path", plan.Residuals[0])
	}
	if plan.Reason == "" {
		c.v1.
			Fatal("a conditionally reversible plan must state a reason")
	}
}
