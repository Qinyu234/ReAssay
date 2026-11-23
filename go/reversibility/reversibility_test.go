package reversibility

import (
	"strings"
	"testing"

	"reassay/world"
)

func TestClassString(t *testing.T) {
	cases := []struct {
		class Class
		want  string
	}{
		{Reversible, "reversible"},
		{Conditional, "conditional"},
		{Irreversible, "irreversible"},
		{Class(99), "unknown"},
	}
	for _, tc := range cases {
		if got := tc.class.String(); got != tc.want {
			t.Fatalf("Class(%d).String() = %q，想要 %q", int(tc.class), got, tc.want)
		}
	}
}

func TestTableCoversAllWorldKinds(t *testing.T) {
	kinds := Kinds()
	worldKinds := world.Kinds()
	if len(kinds) != 17 {
		t.Fatalf("可逆性表有 %d 条，想要 17", len(kinds))
	}
	if len(kinds) != len(worldKinds) {
		t.Fatalf("可逆性表有 %d 条，world 词表有 %d 条", len(kinds), len(worldKinds))
	}
	seen := make(map[world.Kind]bool, len(kinds))
	for _, kind := range kinds {
		if seen[kind] {
			t.Fatalf("%s 在可逆性表里重复", kind)
		}
		seen[kind] = true
	}
	for _, kind := range worldKinds {
		if !seen[kind] {
			t.Fatalf("%s 在 world 词表里，但可逆性表没有它", kind)
		}
	}

	reversible := []world.Kind{
		world.KindRedirect, world.KindRedirectAppend,
		world.KindSedSubst, world.KindSedInsert, world.KindSedDelete, world.KindSedRestore,
		world.KindSplice, world.KindSpliceRestore,
		world.KindUnlink, world.KindCp, world.KindMv, world.KindMkdir,
	}
	conditional := []world.Kind{world.KindRm, world.KindRmUndo, world.KindRmdir}
	irreversible := []world.Kind{world.KindExtEffect, world.KindExtEffectUndo}

	for _, kind := range reversible {
		if got := ClassOf(kind); got != Reversible {
			t.Fatalf("%s 的类别 = %s，想要 reversible", kind, got)
		}
	}
	for _, kind := range conditional {
		if got := ClassOf(kind); got != Conditional {
			t.Fatalf("%s 的类别 = %s，想要 conditional", kind, got)
		}
	}
	for _, kind := range irreversible {
		if got := ClassOf(kind); got != Irreversible {
			t.Fatalf("%s 的类别 = %s，想要 irreversible", kind, got)
		}
	}
}

func TestExternalPlanNeedsCheckpoint(t *testing.T) {
	for _, kind := range []world.Kind{world.KindExtEffect, world.KindExtEffectUndo} {
		t.Run(string(kind), func(t *testing.T) {
			plan := Analyze([]world.Op{{Kind: kind, Path: "remote/main"}})
			if plan.Class != Irreversible {
				t.Fatalf("类别 = %s，想要 irreversible", plan.Class)
			}
			if !plan.NeedsCheckpoint {
				t.Fatal("外部效果必须要求检查点")
			}
			if len(plan.Residuals) != 1 {
				t.Fatalf("残留数 = %d，想要 1", len(plan.Residuals))
			}
			if !strings.Contains(plan.Residuals[0], "remote/main") {
				t.Fatalf("残留 %q 未提到路径", plan.Residuals[0])
			}
			if plan.Reason == "" {
				t.Fatal("不可逆计划必须写原因")
			}
		})
	}
}

func TestRmPlanIsConditional(t *testing.T) {
	for _, kind := range []world.Kind{world.KindRm, world.KindRmUndo, world.KindRmdir} {
		t.Run(string(kind), func(t *testing.T) {
			plan := Analyze([]world.Op{{Kind: kind, Path: "tmp/file"}})
			if plan.Class != Conditional {
				t.Fatalf("类别 = %s，想要 conditional", plan.Class)
			}
			if plan.Class == Irreversible {
				t.Fatal("条件可逆不该当成不可逆")
			}
			if !plan.NeedsCheckpoint {
				t.Fatal("条件可逆必须要求检查点")
			}
			if len(plan.Residuals) != 1 {
				t.Fatalf("残留数 = %d，想要 1", len(plan.Residuals))
			}
			if !strings.HasPrefix(plan.Residuals[0], "conditional: ") {
				t.Fatalf("残留 %q 缺少 conditional: 前缀", plan.Residuals[0])
			}
			if !strings.Contains(plan.Residuals[0], "tmp/file") {
				t.Fatalf("残留 %q 未提到路径", plan.Residuals[0])
			}
			if plan.Reason == "" {
				t.Fatal("条件可逆计划必须写原因")
			}
		})
	}
}

func TestMixedPlanUsesWorstCase(t *testing.T) {
	conditionalPlan := Analyze([]world.Op{
		{Kind: world.KindRedirect, Path: "src/main.go"},
		{Kind: world.KindRm, Path: "tmp/file"},
	})
	if conditionalPlan.Class != Conditional {
		t.Fatalf("混合可逆与条件可逆的类别 = %s，想要 conditional", conditionalPlan.Class)
	}
	if !conditionalPlan.NeedsCheckpoint {
		t.Fatal("含条件可逆操作必须要求检查点")
	}
	if len(conditionalPlan.Residuals) != 1 {
		t.Fatalf("条件可逆残留数 = %d，想要 1", len(conditionalPlan.Residuals))
	}

	mixed := Analyze([]world.Op{
		{Kind: world.KindRedirect, Path: "src/main.go"},
		{Kind: world.KindRm, Path: "tmp/file"},
		{Kind: world.KindExtEffect, Path: "git/main"},
		{Kind: world.KindExtEffect, Path: "docker/image"},
	})
	if mixed.Class != Irreversible {
		t.Fatalf("含外部效果的类别 = %s，想要 irreversible", mixed.Class)
	}
	if !mixed.NeedsCheckpoint {
		t.Fatal("含外部效果必须要求检查点")
	}
	if len(mixed.Residuals) != 3 {
		t.Fatalf("残留数 = %d，想要 3（1 条条件 + 2 条外部路径）", len(mixed.Residuals))
	}
	externalSeen := 0
	for _, residual := range mixed.Residuals {
		if strings.HasPrefix(residual, "conditional: ") {
			continue
		}
		externalSeen++
		if !strings.Contains(residual, "git/main") && !strings.Contains(residual, "docker/image") {
			t.Fatalf("外部残留 %q 未提到路径", residual)
		}
	}
	if externalSeen != 2 {
		t.Fatalf("外部残留数 = %d，想要 2", externalSeen)
	}

	reversibleOnly := Analyze([]world.Op{
		{Kind: world.KindCp, Path: "src/a", Dst: "src/b"},
		{Kind: world.KindMkdir, Path: "src/new"},
	})
	if reversibleOnly.Class != Reversible {
		t.Fatalf("纯可逆计划的类别 = %s，想要 reversible", reversibleOnly.Class)
	}
	if reversibleOnly.NeedsCheckpoint {
		t.Fatal("纯可逆计划不该要求检查点")
	}
	if len(reversibleOnly.Residuals) != 0 {
		t.Fatalf("纯可逆计划残留数 = %d，想要 0", len(reversibleOnly.Residuals))
	}
	if reversibleOnly.Reason != "" {
		t.Fatalf("纯可逆计划原因 = %q，想要空", reversibleOnly.Reason)
	}
}

func TestEmptyPlanIsReversible(t *testing.T) {
	plan := Analyze(nil)
	if plan.Class != Reversible {
		t.Fatalf("空计划类别 = %s，想要 reversible", plan.Class)
	}
	if plan.NeedsCheckpoint {
		t.Fatal("空计划不该要求检查点")
	}
	if len(plan.Residuals) != 0 {
		t.Fatalf("空计划残留数 = %d，想要 0", len(plan.Residuals))
	}
}

func TestUnknownKindIsRefused(t *testing.T) {
	unknown := world.Kind("fs.future")
	if class := ClassOf(unknown); class != Irreversible {
		t.Fatalf("未知种类的类别 = %s，想要 irreversible", class)
	}
	plan := Analyze([]world.Op{{Kind: unknown, Path: "src/future"}})
	if plan.Class != Irreversible {
		t.Fatalf("未知种类计划类别 = %s，想要 irreversible", plan.Class)
	}
	if !plan.NeedsCheckpoint {
		t.Fatal("未知种类必须要求检查点")
	}
	if !strings.Contains(plan.Reason, "unknown") {
		t.Fatalf("未知种类原因 = %q，未说明 unknown", plan.Reason)
	}
	if len(plan.Residuals) != 1 || !strings.Contains(plan.Residuals[0], "fs.future") {
		t.Fatalf("未知种类残留 = %v，未提到种类", plan.Residuals)
	}
}
