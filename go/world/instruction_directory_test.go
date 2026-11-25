package world

import "testing"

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
