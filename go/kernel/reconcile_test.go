package kernel

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func hostPath(k *K, inner string) string {
	return filepath.Join(k.World().Root(), filepath.FromSlash(inner))
}

func TestReconcileCreatesBaselineOnly(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), ""); err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatalf("Reconcile：%v", err)
	}
	if !res.Created {
		t.Fatal("第一次对账应当建立基准")
	}
	if res.Seq != 0 || res.Pairs != 0 {
		t.Fatalf("建立基准不该写链：seq=%d pairs=%d", res.Seq, res.Pairs)
	}
	if res.Time == 0 {
		t.Fatal("基准时间不能是 0")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("链上应当只有保存那一条，实际 %d 条", len(records))
	}
}

func TestReconcileRecordsExternalSplice(t *testing.T) {
	k := openK(t)
	prior := []byte("hello world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", prior, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reconcile(Meta{Actor: ActorExternal}); err != nil {
		t.Fatal(err)
	}

	next := []byte("hello brave world\n")
	if err := os.WriteFile(hostPath(k, "a.txt"), next, 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatalf("Reconcile：%v", err)
	}
	if res.Created || res.Pairs != 1 || res.Changed != 1 || res.Added != 0 || res.Removed != 0 {
		t.Fatalf("对账结果 = %+v", res)
	}
	if res.Seq == 0 || res.Hash == "" {
		t.Fatalf("补账应当写一条记录：%+v", res)
	}

	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if last.Actor != string(ActorExternal) {
		t.Fatalf("actor = %q，想要 %q", last.Actor, ActorExternal)
	}
	if last.Stamp == "" {
		t.Fatal("补账记录没有逻辑戳")
	}
	if got := last.Pairs[0].Forward.Kind; got != world.KindSplice {
		t.Fatalf("正向指令 = %s，想要 %s", got, world.KindSplice)
	}

	if _, err := k.Chain().Undo(k.World()); err != nil {
		t.Fatalf("撤销：%v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != string(prior) {
		t.Fatalf("撤销后内容 = %q，想要 %q", got, prior)
	}
}

func TestReconcileRecordsRemoval(t *testing.T) {
	k := openK(t)
	prior := []byte("keep me\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", prior, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reconcile(Meta{Actor: ActorExternal}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(hostPath(k, "a.txt")); err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatalf("Reconcile：%v", err)
	}
	if res.Removed != 1 || res.Pairs != 1 {
		t.Fatalf("对账结果 = %+v", res)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if got := last.Pairs[0].Forward.Kind; got != world.KindRm {
		t.Fatalf("正向指令 = %s，想要 %s", got, world.KindRm)
	}
	if _, pending, err := k.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("对账成功后不该留下中断记号")
	}
	if _, err := k.Chain().Undo(k.World()); err != nil {
		t.Fatalf("撤销：%v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != string(prior) {
		t.Fatalf("撤销后内容 = %q，想要 %q", got, prior)
	}
}

func TestReconcileNoChangeWritesNoRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reconcile(Meta{Actor: ActorExternal}); err != nil {
		t.Fatal(err)
	}
	before, err := k.Chain().Head()
	if err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created || res.Pairs != 0 || res.Seq != 0 {
		t.Fatalf("没有改动却记了账：%+v", res)
	}
	after, err := k.Chain().Head()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("没有改动却让链头从 %d 变成 %d", before, after)
	}
}

func TestReconcileRefusesAnonymous(t *testing.T) {
	k := openK(t)
	if _, err := k.Reconcile(Meta{}); !errors.Is(err, ErrNoActor) {
		t.Fatalf("匿名对账应当被拒，得到 %v", err)
	}
}
