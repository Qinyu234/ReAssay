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
		t.Fatalf("造默认能力：%v", err)
	}
	call := Call{
		ID: "call-ext", Name: "bash",
		Arguments: `{"command":"git push"}`,
	}
	allowed := &Executor{allowIrreversible: true}
	op, err := allowed.plan(capability, "s1", call)
	if err != nil || op.Denied {
		t.Fatalf("AllowIrreversible 为真时该放行：op=%+v err=%v", op, err)
	}
	if op.Kind != "execute" || !op.Writes || op.Reversibility != "irreversible" {
		t.Fatalf("外部命令的计划 = %+v", op)
	}
	if len(op.Residuals) == 0 {
		t.Fatalf("外部命令没留下残余说明：%+v", op)
	}

	denied := &Executor{}
	op, err = denied.plan(capability, "s1", call)
	if err == nil || !op.Denied {
		t.Fatalf("默认该拒绝不可逆操作：op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, "检查点") {
		t.Fatalf("拒绝理由没说明检查点：%q", op.Reason)
	}
}

func TestPlanRejectsUnparsableBash(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("造默认能力：%v", err)
	}
	e := &Executor{}
	op, err := e.plan(capability, "s1", Call{
		ID: "call-bad", Name: "bash", Arguments: `{"command":"|"}`,
	})
	if err == nil || !op.Denied {
		t.Fatalf("解析失败的命令没被拒：op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, "bash 解析失败") {
		t.Fatalf("拒绝理由 = %q", op.Reason)
	}
}

func TestPlanEditIsReversibleSplice(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("造默认能力：%v", err)
	}
	op, err := (&Executor{}).plan(capability, "s1", Call{
		ID: "call-edit", Name: "edit",
		Arguments: `{"path":"a.txt","old":"one","new":"two"}`,
	})
	if err != nil || op.Denied {
		t.Fatalf("edit 计划失败：op=%+v err=%v", op, err)
	}
	if op.Kind != "write" || op.Path != "a.txt" || op.Reversibility != "reversible" {
		t.Fatalf("edit 的计划 = %+v", op)
	}
	if op.NeedsCheckpoint {
		t.Fatalf("可逆 edit 不该要检查点：%+v", op)
	}
}

func TestPlanRejectsMalformedAndUnknown(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("造默认能力：%v", err)
	}
	e := &Executor{}
	cases := []struct {
		name string
		call Call
		want string
	}{
		{"坏参数", Call{ID: "c1", Name: "read", Arguments: `{`}, "参数读不出来"},
		{"空路径", Call{ID: "c2", Name: "write", Arguments: `{"path":""}`}, "path 是空的"},
		{"未知工具", Call{ID: "c3", Name: "nosuch", Arguments: `{}`}, "没有这个工具"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			op, err := e.plan(capability, "s1", tc.call)
			if err == nil || !op.Denied {
				t.Fatalf("没被拒：op=%+v err=%v", op, err)
			}
			if !strings.Contains(op.Reason, tc.want) {
				t.Fatalf("理由 = %q，期望含 %q", op.Reason, tc.want)
			}
		})
	}
}

func TestPlanBashUsesAtomEffects(t *testing.T) {
	capability, err := localCapability("s1")
	if err != nil {
		t.Fatalf("造默认能力：%v", err)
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
		t.Fatalf("条件可逆计划 = %+v", op)
	}
	if len(op.Residuals) == 0 || op.Reason == "" {
		t.Fatalf("条件可逆计划缺残留或理由：%+v", op)
	}
}
