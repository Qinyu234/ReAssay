package world

import (
	"testing"
	"time"
)

func captureAtScale(t *testing.T, count int) {
	t.Helper()
	shared := []byte("bytes shared with the single-file world\n")

	single := tempWorld(t)
	if err := single.WriteBytes("shared.txt", shared); err != nil {
		t.Fatal(err)
	}
	one, err := single.Capture()
	if err != nil {
		t.Fatal(err)
	}

	w := tempWorld(t)
	buildScaleWorld(t, w, count, shared)
	t.Cleanup(func() {
		if err := removeParallel(w.Root()); err != nil {
			t.Logf("parallel cleanup of the scale world failed (left for TempDir to remove): %v", err)
		}
	})

	start := time.Now()
	snapshot, err := w.Capture()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}

	if want := count + 1; len(snapshot.Files) != want {
		t.Fatalf("snapshot has %d files, want %d", len(snapshot.Files), want)
	}
	rawTotal := verifyScaleSnapshot(t, snapshot, count, shared, one)
	storedTotal := blobBytes(t, w)
	t.Logf("Capture of %d files took %v (%v per file on average)", len(snapshot.Files), elapsed, elapsed/time.Duration(len(snapshot.Files)))
	t.Logf("raw bytes %d, object store on disk %d, compression ratio %.3f", rawTotal, storedTotal, float64(storedTotal)/float64(rawTotal))
}
