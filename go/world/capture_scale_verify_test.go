package world

import "testing"

func verifyScaleSnapshot(t *testing.T, snapshot *Snapshot, count int, shared []byte, one *Snapshot) int64 {
	t.Helper()
	var rawTotal int64
	for index := 0; index < count; index++ {
		path := scalePath(index)
		content := scaleContent(index)
		rawTotal += int64(len(content))
		digest, ok := snapshot.Files[path]
		if !ok {
			t.Fatalf("snapshot missed %s", path)
		}
		if want := digestOf(content); digest != want {
			t.Fatalf("digest of %s = %s, want %s", path, digest, want)
		}
	}
	rawTotal += int64(len(shared))
	if digest, ok := snapshot.Files["shared.txt"]; !ok || digest != digestOf(shared) {
		t.Fatalf("shared.txt = %q ok=%v, want %s", digest, ok, digestOf(shared))
	}
	if one.Files["shared.txt"] != snapshot.Files["shared.txt"] {
		t.Fatalf("the same file has different digests: single-file world %s, multi-file world %s",
			one.Files["shared.txt"], snapshot.Files["shared.txt"])
	}
	return rawTotal
}
