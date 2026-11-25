package executor

import (
	"encoding/json"
	"strings"
	"testing"

	"reassay/reversibility"
	"reassay/world"
)

func TestPlanExternalBashIsIrreversible(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	call := Call{
		ID: "call-ext", Name: "bash",
		Arguments: `{"command":"git push"}`,
	}
	allowed := &Executor{allowIrreversible: true}
	op, err := allowed.plan(capability, "s1", call)
	if err != nil || op.Denied {
		t.Fatalf("with AllowIrreversible true it should be allowed: op=%+v err=%v", op, err)
	}
	if op.Kind != "execute" || !op.Writes || op.Reversibility != "irreversible" {
		t.Fatalf("external command plan = %+v", op)
	}
	if len(op.Residuals) == 0 {
		t.Fatalf("external command left no residual notes: %+v", op)
	}

	denied := &Executor{}
	op, err = denied.plan(capability, "s1", call)
	if err == nil || !op.Denied {
		t.Fatalf("the default should deny irreversible operations: op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, "checkpoint") {
		t.Fatalf("denial reason does not mention a checkpoint: %q", op.Reason)
	}
}

func TestPlanRejectsUnparsableBash(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	e := &Executor{}
	op, err := e.plan(capability, "s1", Call{
		ID: "call-bad", Name: "bash", Arguments: `{"command":"|"}`,
	})
	if err == nil || !op.Denied {
		t.Fatalf("an unparsable command was not denied: op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, "bash parse failed") {
		t.Fatalf("denial reason = %q", op.Reason)
	}
}

func TestPlanEditIsReversibleSplice(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	op, err := (&Executor{}).plan(capability, "s1", Call{
		ID: "call-edit", Name: "edit",
		Arguments: `{"path":"a.txt","old":"one","new":"two"}`,
	})
	if err != nil || op.Denied {
		t.Fatalf("edit plan failed: op=%+v err=%v", op, err)
	}
	if op.Kind != "write" || op.Path != "a.txt" || op.Reversibility != "reversible" {
		t.Fatalf("edit plan = %+v", op)
	}
	if op.NeedsCheckpoint {
		t.Fatalf("a reversible edit must not need a checkpoint: %+v", op)
	}
}

func TestPlanRejectsMalformedAndUnknown(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	e := &Executor{}
	cases := []struct {
		name string
		call Call
		want string
	}{
		{"bad arguments", Call{ID: "c1", Name: "read", Arguments: `{`}, "cannot read arguments"},
		{"empty path", Call{ID: "c2", Name: "write", Arguments: `{"path":""}`}, "path is empty"},
		{"unknown tool", Call{ID: "c3", Name: "nosuch", Arguments: `{}`}, "unknown tool"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			op, err := e.plan(capability, "s1", tc.call)
			if err == nil || !op.Denied {
				t.Fatalf("not denied: op=%+v err=%v", op, err)
			}
			if !strings.Contains(op.Reason, tc.want) {
				t.Fatalf("reason = %q, want it to contain %q", op.Reason, tc.want)
			}
		})
	}
}

func TestPlanBashUsesAtomEffects(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("create default capability: %v", err)
	}
	cases := []struct {
		command       string
		reversibility string
		checkpoint    bool
		denied        bool
	}{
		{"go build ./...", "reversible", false, false},
		{"git status", "reversible", false, false},
		{"docker ps", "reversible", false, false},
		{"touch a.txt", "reversible", false, false},
		{"rm a.txt", "conditional", true, false},
		{"rmdir d", "conditional", true, false},
		{"git push", "irreversible", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.command, func(t *testing.T) {
			op, err := (&Executor{}).plan(capability, "s1", Call{
				ID: "call-bash", Name: "bash",
				Arguments: `{"command":` + quoteJSON(t, tc.command) + `}`,
			})
			if op.Denied != tc.denied {
				t.Fatalf("denied = %v, want %v (op=%+v err=%v)", op.Denied, tc.denied, op, err)
			}
			if op.Reversibility != tc.reversibility {
				t.Fatalf("reversibility = %q, want %q", op.Reversibility, tc.reversibility)
			}
			if op.NeedsCheckpoint != tc.checkpoint {
				t.Fatalf("needs checkpoint = %v, want %v", op.NeedsCheckpoint, tc.checkpoint)
			}
		})
	}
}

func quoteJSON(t *testing.T, text string) string {
	t.Helper()
	raw, err := json.Marshal(text)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestApplyPlanConditionalNeedsCheckpoint(t *testing.T) {
	op := Operation{}
	applyPlan(&op, reversibility.Analyze([]world.Op{{Kind: world.KindRm, Path: "tmp/file"}}))
	if op.Reversibility != "conditional" || !op.NeedsCheckpoint {
		t.Fatalf("conditionally reversible plan = %+v", op)
	}
	if len(op.Residuals) == 0 || op.Reason == "" {
		t.Fatalf("conditionally reversible plan lacks residuals or a reason: %+v", op)
	}
}
