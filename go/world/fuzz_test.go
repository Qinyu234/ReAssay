package world_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reassay/world"
)

const fuzzMaxInput = 256 << 10

func FuzzResolvePath(f *testing.F) {
	parent := f.TempDir()

	outside := filepath.Join(parent, "outside.txt")
	if err := os.WriteFile(outside, []byte("OUTSIDE-SENTINEL"), 0o644); err != nil {
		f.Fatalf("write outside sentinel: %v", err)
	}

	w, err := world.Open(filepath.Join(parent, "world"))
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	if err := w.WriteBytes("known.txt", []byte("INSIDE-KNOWN")); err != nil {
		f.Fatalf("write known file: %v", err)
	}

	seeds := []string{
		"known.txt",
		"",
		"../outside.txt",
		`..\outside.txt`,
		"/outside.txt",
		`C:\outside.txt`,
		"a/../outside.txt",
		"known.txt/",
		".env",
		`\\?\C:\outside.txt`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, relative string) {
		if len(relative) > fuzzMaxInput {
			t.Skip()
		}

		got, err := w.ReadBytes(relative)
		if err != nil {
			return
		}

		if relative != "known.txt" {
			t.Fatalf("ReadBytes(%q) succeeded; only known.txt may resolve in this world", relative)
		}
		if string(got) != "INSIDE-KNOWN" {
			t.Fatalf("ReadBytes(%q) = %q, want the known in-world bytes", relative, got)
		}
		files, err := w.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		found := false
		for _, file := range files {
			if file == relative {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("ReadBytes(%q) succeeded but the path is not in List(): %v", relative, files)
		}
	})
}

func FuzzSpliceOp(f *testing.F) {
	const maxTotal = 64 << 10

	w, err := world.Open(f.TempDir())
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	const path = "fuzz/splice.bin"

	f.Add([]byte("hello world"), []byte("hello brave world"))
	f.Add([]byte{}, []byte("brand new file"))
	f.Add([]byte("delete me"), []byte{})
	f.Add([]byte{0x00, 0x01, 0x02, 0x03}, []byte{0xff, 0x00, 0x02, 0x03, 0x04})

	f.Fuzz(func(t *testing.T, prior, content []byte) {
		if len(prior) > maxTotal || len(content) > maxTotal || len(prior)+len(content) > maxTotal {
			t.Skip()
		}

		if err := w.WriteBytes(path, prior); err != nil {
			t.Fatalf("reset file: %v", err)
		}
		op, ok := world.SpliceOp(path, prior, content)
		if !ok {
			return
		}
		if len(op.Content) == 0 {
			t.Fatalf("SpliceOp returned ok with an empty insertion; no locatable inverse")
		}
		again, okAgain := world.SpliceOp(path, prior, content)
		if !okAgain || !reflect.DeepEqual(op, again) {
			t.Fatalf("SpliceOp is not deterministic: %+v vs %+v", op, again)
		}
		if err := op.Apply(w); err != nil {
			t.Fatalf("apply splice: %v", err)
		}
		got, err := w.ReadBytes(path)
		if err != nil {
			t.Fatalf("read after splice: %v", err)
		}
		if !bytes.Equal(got, content) {
			t.Fatalf("splice roundtrip mismatch: len(prior)=%d len(content)=%d off=%d drop=%d len(insert)=%d len(got)=%d",
				len(prior), len(content), op.Off, op.Drop, len(op.Content), len(got))
		}
	})
}
