package world

import (
	"errors"
	"reflect"
	"testing"
)

// roundTrip 在一条指令上验证 inverse∘forward ＝ 恒等（世界快照相同）。
func roundTrip(t *testing.T, op Op, setup map[string]string) {
	t.Helper()
	w := tempWorld(t)
	for name, content := range setup {
		if err := w.WriteBytes(name, []byte(content)); err != nil {
			t.Fatalf("setup %s: %v", name, err)
		}
	}
	before, err := w.snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	after, err := w.snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("round trip changed the world:\nbefore %v\nafter  %v", keys(before), keys(after))
	}
}

func keys(world map[string][]byte) map[string]string {
	out := make(map[string]string, len(world))
	for name, content := range world {
		out[name] = string(content)
	}
	return out
}

func TestRedirectRoundTripExistingFile(t *testing.T) {
	roundTrip(t, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("new\n")},
		map[string]string{"a.txt": "old\n"})
}

func TestRedirectRoundTripNewFile(t *testing.T) {
	roundTrip(t, Op{Kind: KindRedirect, Path: "new.txt", Content: []byte("hi\n")}, nil)
}

func TestRedirectAppendRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindRedirectAppend, Path: "a.txt", Content: []byte("more\n")},
		map[string]string{"a.txt": "start\n"})
}

func TestSedSubstRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindSedSubst, Path: "a.txt", From: 2, To: 2, Content: []byte("X\n")},
		map[string]string{"a.txt": "a\nb\nc\n"})
}

func TestSedInsertRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindSedInsert, Path: "a.txt", After: 2, Content: []byte("N\n")},
		map[string]string{"a.txt": "a\nb\nc\n"})
}

func TestSedDeleteRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindSedDelete, Path: "a.txt", From: 2, To: 2},
		map[string]string{"a.txt": "a\nb\nc\n"})
}

func TestCpRoundTripExistingTarget(t *testing.T) {
	roundTrip(t, Op{Kind: KindCp, Src: "a.txt", Dst: "b.txt"},
		map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
}

func TestCpRoundTripNewTarget(t *testing.T) {
	roundTrip(t, Op{Kind: KindCp, Src: "a.txt", Dst: "b.txt"},
		map[string]string{"a.txt": "a\n"})
}

func TestMvRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindMv, Src: "a.txt", Dst: "b.txt"},
		map[string]string{"a.txt": "a\n"})
}

func TestMkdirRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindMkdir, Path: "d"}, nil)
}

func TestRmdirRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.CreateDir("d"); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindRmdir, Path: "d"}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatal(err)
	}
	if ok, _ := w.IsDir("d"); ok {
		t.Fatal("rmdir left the directory")
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	if ok, _ := w.IsDir("d"); !ok {
		t.Fatal("inverse did not restore the directory")
	}
}

func TestRmRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindRm, Path: "a.txt"}, map[string]string{"a.txt": "a\n"})
}

func TestRmUndoWithoutHiddenPreImage(t *testing.T) {
	w := tempWorld(t)
	// 没有摘要的 rm_undo 连「要还哪份字节」都不知道，任何情况下都不该执行。
	err := Op{Kind: KindRmUndo, Path: "a.txt"}.Apply(w)
	if err == nil {
		t.Fatal("rm_undo on a visible file succeeded")
	}
	if !errors.Is(err, ErrUnverifiedRmUndo) {
		t.Fatalf("rm_undo error = %v, want ErrUnverifiedRmUndo", err)
	}
}

// 前像在标记被踩掉之后仍然撤销得回来：字节在对象库里，按摘要取回。
func TestRmUndoAfterPathRecreated(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	rm := Op{Kind: KindRm, Path: "p"}
	inverse, err := rm.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := rm.Apply(w); err != nil {
		t.Fatal(err)
	}
	// 同一路径又被写出来：隐藏标记被清掉。
	if err := w.WriteBytes("p", []byte("NEW\n")); err != nil {
		t.Fatal(err)
	}
	if w.IsHidden("p") {
		t.Fatal("重建同名文件之后标记还留着")
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("撤销 rm：%v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original\n" {
		t.Fatalf("撤销后 = %q，应当 = %q", got, "original\n")
	}
}

// 内容锚定的关键性质：别的行插到前面之后，撤销仍然改对的那些行。
func TestSedRestoreIsContentAnchored(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a\nb\nc\n")); err != nil {
		t.Fatal(err)
	}
	edit := Op{Kind: KindSedSubst, Path: "a.txt", From: 2, To: 2, Content: []byte("X\n")}
	inverse, err := edit.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := edit.Apply(w); err != nil {
		t.Fatal(err)
	}
	// 在执行与撤销之间插一行：按行号寻址的逆元会改错，按内容锚定的不会。
	if err := w.WriteBytes("a.txt", []byte("a\nN\nX\nc\n")); err != nil {
		t.Fatal(err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("inverse: %v", err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\nN\nb\nc\n"; got != want {
		t.Fatalf("restore landed on the wrong lines:\ngot  %q\nwant %q", got, want)
	}
}

func TestChainAppendAndUndo(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("old\n")); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("new\n")}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatal(err)
	}
	record, err := chain.Append("echo new > a.txt", []Pair{{Forward: op, Inverse: inverse}})
	if err != nil {
		t.Fatal(err)
	}
	if record.Seq != 1 {
		t.Fatalf("seq = %d", record.Seq)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "old\n" {
		t.Fatalf("after undo: %q", got)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("chain has %d records, want 2", len(records))
	}
}
