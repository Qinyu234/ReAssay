package world

import "testing"

func TestEffectPairRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("before\n")); err != nil {
		t.Fatal(err)
	}
	filesBefore, err := w.List()
	if err != nil {
		t.Fatal(err)
	}

	want := Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
		Why:          "the workspace was dirty before the run",
	}
	pair, err := EffectPair(want)
	if err != nil {
		t.Fatal(err)
	}
	if pair.Forward.Kind != KindExtEffect || pair.Inverse.Kind != KindExtEffectUndo {
		t.Fatalf("kind = %s / %s", pair.Forward.Kind, pair.Inverse.Kind)
	}
	if pair.Forward.Path != "" || pair.Inverse.Path != "" {
		t.Fatalf("ext.* paths should not include the world path: %q / %q", pair.Forward.Path, pair.Inverse.Path)
	}
	if pair.Forward.Note != pair.Inverse.Note {
		t.Fatal("the Note of a forward/inverse pair must be byte-identical")
	}
	got, err := ParseEffect(pair.Forward)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ParseEffect = %+v, want %+v", got, want)
	}

	if err := pair.Forward.Apply(w); err != nil {
		t.Fatalf("ext.effect Apply: %v", err)
	}
	filesAfter, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(filesAfter) != len(filesBefore) || filesAfter[0] != filesBefore[0] {
		t.Fatalf("ext.effect Apply changed the world: %v -> %v", filesBefore, filesAfter)
	}
	if len(Record{Pairs: []Pair{pair}}.Paths()) != 0 {
		t.Fatal("the ext.effect footprint must be empty")
	}
}
