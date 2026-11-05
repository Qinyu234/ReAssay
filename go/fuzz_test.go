// Fuzz targets: properties that must hold for *arbitrary* input, not just the
// cases a human thought of. Run via `bash scripts/go_quality.sh` (2s each) or
// directly: go test -run='^$' -fuzz=FuzzStorePutGet -fuzztime=30s ./...
//
// No panics, no silent corruption, no untyped denials. Each target states the
// invariant in the failure message so a crash is self-explanatory.

package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func FuzzStorePutGet(f *testing.F) {
	f.Add([]byte("alpha"))
	f.Add([]byte(""))
	f.Add([]byte("\x00\xff\x80\n"))
	f.Add([]byte(strings.Repeat("x", 4096)))
	f.Fuzz(func(t *testing.T, data []byte) {
		s, err := OpenStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		id, err := s.Put(data)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.Get(id)
		if err != nil {
			t.Fatalf("a written object must be readable: %v", err)
		}
		if !bytes.Equal(got, data) {
			t.Fatal("a content-addressed round trip must not change bytes")
		}
		again, err := s.Put(data)
		if err != nil {
			t.Fatal(err)
		}
		if again != id {
			t.Fatal("the same bytes must always map to the same id")
		}
	})
}

func FuzzParseMode(f *testing.F) {
	for _, seed := range []string{"replay", "explore", "", "REPLAY", " replay", "explore\n", "\x00"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		mode, err := ParseMode(value)
		if err != nil {
			if !errors.Is(err, ErrUnsupported) {
				t.Fatalf("an unknown mode must fail with ErrUnsupported, got %v", err)
			}
			return
		}
		origin := mode.Origin()
		if origin != OriginPin && origin != OriginAcquire {
			t.Fatalf("a valid mode must declare one of the two input origins, got %q", origin)
		}
	})
}

func FuzzSnapshotID(f *testing.F) {
	f.Add("parent", "a.md", "blob")
	f.Add("", "", "")
	f.Add("p", "a=b", "\x00")
	f.Fuzz(func(t *testing.T, parent, key, blob string) {
		files := map[string]string{key: blob}
		a := SnapshotID(parent, files)
		if a == "" {
			t.Fatal("a snapshot must be addressable")
		}
		if b := SnapshotID(parent, files); a != b {
			t.Fatal("snapshot ids must not depend on a clock or map iteration order")
		}
		if SnapshotID(parent, map[string]string{key: blob + "x"}) == a {
			t.Fatal("a content change must change the snapshot id")
		}
		if SnapshotID(parent+"x", files) == a {
			t.Fatal("a different parent must change the snapshot id")
		}
	})
}

func FuzzGrantAuthorize(f *testing.F) {
	f.Add(int64(0), int64(0), int64(0), "read@2")
	f.Add(int64(1000), int64(2000), int64(1500), "read@2")
	f.Add(int64(-1), int64(-1), int64(-1), "")
	f.Fuzz(func(t *testing.T, issued, expires, checkpoint int64, version string) {
		variant, err := LookupVariant("read@2")
		if err != nil {
			t.Fatal(err)
		}
		tool := variant.Build()
		g := Grant{
			V: FormatVersion, Kind: KindGrant, GrantID: "fuzz",
			Capability: tool.Capability(), Version: version,
			IssuedBy: "human:local", IssuedAt: issued, ExpiresAt: expires,
		}
		err = g.Authorize(tool, checkpoint, checkpoint)
		if err == nil {
			return
		}
		var d Denied
		if !errors.As(err, &d) {
			t.Fatalf("every refusal must be a typed Denied, got %v", err)
		}
		switch d.Denial {
		case DenialNoGrant, DenialNotYet, DenialExpired, DenialNotCausal, DenialApprover:
		default:
			t.Fatalf("unknown denial code %q", d.Denial)
		}
	})
}

func FuzzPinnedInputs(f *testing.F) {
	f.Add("a.md,b.md,c.md", true)
	f.Add("", false)
	f.Add("a", true)
	f.Fuzz(func(t *testing.T, keys string, withIn bool) {
		var samples []Observation
		for _, key := range strings.Split(keys, ",") {
			in := "blob"
			if !withIn {
				in = ""
			}
			samples = append(samples, Observation{Key: key, In: in, Out: "out"})
		}
		got, err := PinnedInputs(RunRecord{RunID: "fuzz", Samples: samples})
		if err != nil {
			if !errors.Is(err, ErrMissingPin) {
				t.Fatalf("only a missing input may refuse to pin, got %v", err)
			}
			return
		}
		if got.Origin != OriginPin {
			t.Fatal("pinned inputs must declare the pin origin")
		}
		if len(got.Obs) != len(samples) {
			t.Fatal("pinning must not silently drop observations")
		}
		for i, obs := range got.Obs {
			if obs.Key != samples[i].Key || obs.In != samples[i].In || obs.Out != samples[i].Out {
				t.Fatalf("pinning must preserve each observation verbatim at %d", i)
			}
		}
	})
}
