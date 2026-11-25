package executor

import (
	"encoding/json"
	"reassay/reversibility"
	"reassay/world"
	"testing"
)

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
	}{{"go build ./...", "reversible", false, false}, {"git status",
		"reversible", false, false}, {"docker ps", "reversible",
		false, false}, {"touch a.txt", "reversible", false, false},
		{"rm a.txt", "conditional", true, false}, {"rmdir d",
			"conditional", true, false}, {"git push", "irreversible", true, true}}
	for _, tc := range cases {
		t.Run(tc.command, func(t *testing.T) { (&reassayLit179835f3Capture{v0: capability, v1: tc}).reassayLit179835f3(t) })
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
	__ractx := &_ra44deff41Ctx{v0: t}
	defer func() {
		value := recover()
		_ra44deff41RecoverReturn(value)
	}()
	defer func() {
		_ra44deff41RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra44deff41Ctx struct {
	v0     *testing.T
	v1     Operation
	defers []func()
}

func (__ractx *_ra44deff41Ctx) _ra44deff41Step1() {
	__ractx.v1 = Operation{}
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Step2() {
	applyPlan(&__ractx.v1, reversibility.Analyze([]world.Op{{Kind: world.KindRm, Path: "tmp/file"}}))
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Cond4() bool {
	return __ractx.v1.Reversibility != "conditional" || !__ractx.v1.NeedsCheckpoint
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Step6() {
	__ractx.v0.Fatalf("conditionally reversible plan = %+v", __ractx.v1)
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Then5() {
	__ractx._ra44deff41Step6()
}
func (__ractx *_ra44deff41Ctx) _ra44deff41If3() {
	if __ractx._ra44deff41Cond4() {
		__ractx._ra44deff41Then5()
	}
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Cond8() bool {
	return len(__ractx.v1.Residuals) == 0 || __ractx.v1.Reason == ""
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Step10() {
	__ractx.v0.Fatalf("conditionally reversible plan lacks residuals or a reason: %+v", __ractx.v1)
}
func (__ractx *_ra44deff41Ctx) _ra44deff41Then9() {
	__ractx._ra44deff41Step10()
}
