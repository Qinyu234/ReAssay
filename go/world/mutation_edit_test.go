package world

import "testing"

func TestEditOpsRequireReadablePreImage(t *testing.T) {
	cases := []struct {
		kind Kind
		op   Op
	}{
		{KindSedSubst, Op{Kind: KindSedSubst, Path: "missing.txt", From: 1, To: 1, Content: []byte("x\n")}},
		{KindSedInsert, Op{Kind: KindSedInsert, Path: "missing.txt", After: 1, Content: []byte("x\n")}},
		{KindSedDelete, Op{Kind: KindSedDelete, Path: "missing.txt", From: 1, To: 1}},
		{KindSplice, Op{Kind: KindSplice, Path: "missing.txt", Off: 0, Drop: 0, Content: []byte("x")}},
	}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			w := tempWorld(t)
			if err := tc.op.Apply(w); err == nil {
				t.Fatalf("%s returned nil for a missing file; the before-image read error was swallowed", tc.kind)
			}
			files, err := w.List()
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 0 {
				t.Fatalf("%s left files behind after failing: %v", tc.kind, files)
			}
		})
	}
}

func TestSedSubstOutOfRangeIsRejected(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("only\n")); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindSedSubst, Path: "a.txt", From: 5, To: 5, Content: []byte("x\n")}
	if err := op.Apply(w); err == nil {
		t.Fatal("sed_subst with an out-of-range line number returned nil, want an error")
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "only\n" {
		t.Fatalf("a failed sed_subst modified the file: %q", got)
	}
}
