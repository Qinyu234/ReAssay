package world_test

import (
	"testing"

	"reassay/world"
)

const fuzzMaxInput = 256 << 10

func FuzzResolvePath(f *testing.F) {
	w := newFuzzResolveWorld(f)
	seeds := fuzzResolveSeeds()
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
