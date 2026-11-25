package world

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestObjectStoreConcurrentPutSameContent(t *testing.T) {
	w := tempWorld(t)
	raw := bytes.Repeat([]byte("concurrent writes of the same before-image\n"), 1024)

	const writers = 8
	type outcome struct {
		digest string
		err    error
	}
	done := make(chan outcome, writers)
	var group sync.WaitGroup
	for writer := 0; writer < writers; writer++ {
		group.Add(1)
		go func() {
			defer group.Done()
			digest, err := w.objects.put(raw)
			done <- outcome{digest: digest, err: err}
		}()
	}
	group.Wait()
	close(done)

	want := digestOf(raw)
	for item := range done {
		if item.err != nil {
			t.Fatalf("concurrent put failed: %v", item.err)
		}
		if item.digest != want {
			t.Fatalf("digest = %s, want %s", item.digest, want)
		}
	}

	entries, err := os.ReadDir(filepath.Dir(w.objects.blobPath(want)))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != want[2:] {
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("blob directory = %v, want exactly one %s", names, want[2:])
	}

	got, ok, err := w.objects.get(want)
	if _raAny(func() bool {
		return err != nil
	}, func() bool {
		return !ok
	}, func() bool {
		return !bytes.Equal(got, raw)
	}) {
		t.Fatalf("cannot read back after concurrent put: ok=%v err=%v", ok, err)
	}
}
