package world

import "testing"

func TestSuspiciousButLegalPathsAreAccepted(t *testing.T) {
	w := tempWorld(t)
	legal := []string{
		`notes~draft.txt`,
		`a~1b.txt`,
		`dir~/file.txt`,
		`my file.txt`,
		`space .txt`,
		`naïve-notes.txt`,
		`résumé~report.md`,
		`foo..bar`,
		`100%~done.txt`,
		`~leading-tilde`,
		`version~2-final`,
		`dir with space/f`,
	}
	for _, name := range legal {
		if err := w.WriteBytes(name, []byte("ok:"+name)); err != nil {
			t.Errorf("WriteBytes(%q) = %v, want success", name, err)
			continue
		}
		got, err := w.Read(name)
		if err != nil {
			t.Errorf("Read(%q) = %v, want success", name, err)
			continue
		}
		if got != "ok:"+name {
			t.Errorf("Read(%q) = %q", name, got)
		}
	}
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != len(legal) {
		t.Fatalf("list has %d files, want %d: %v", len(files), len(legal), files)
	}
}
