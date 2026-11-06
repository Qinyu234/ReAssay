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
	"reflect"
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

// FuzzSeekFrameAgreement: the heart of time travel. For *arbitrary* chains,
// Seek (bidirectional nearest-checkpoint replay) must reconstruct exactly the
// same world as FrameFilesAll (single forward scan) and as a pure forward
// reference replay — for every target frame. A mismatch is either a silent
// state divergence or a replay bug; both are unacceptable because replay is the
// source of truth.
func FuzzSeekFrameAgreement(f *testing.F) {
	f.Add([]byte{1, 0, 0, 0, 0})
	f.Add([]byte{10, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{48, 4, 0, 0, 0, 4, 1, 0, 0, 0, 4, 2, 0, 0, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		frames := fzDecodeChain(data)
		if len(frames) == 0 {
			return
		}
		j := &Journal{snapshots: frames}
		all := j.FrameFilesAll()
		if len(all) != len(frames) {
			t.Fatalf("FrameFilesAll returned %d worlds for %d frames", len(all), len(frames))
		}
		for target := 0; target < len(frames); target++ {
			got, _, err := j.Seek(target)
			if err != nil {
				t.Fatalf("arbitrary chain must seek target %d without error: %v", target, err)
			}
			want := fzReferenceReplay(frames, target)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Seek(target=%d) diverges from reference replay", target)
			}
			if !reflect.DeepEqual(all[target], want) {
				t.Fatalf("FrameFilesAll[%d] diverges from reference replay", target)
			}
			if !reflect.DeepEqual(got, all[target]) {
				t.Fatalf("Seek(target=%d) diverges from FrameFilesAll", target)
			}
		}
	})
}

// FuzzMinimalEditLossless: the instruction-level compression must be lossless for
// *every* before/after pair, including multibyte UTF-8, NUL bytes, and empty
// strings. The edit is recorded as one minimal instruction, so a reconstruction
// mismatch would mean the recorded delta cannot replay to the intended text.
func FuzzMinimalEditLossless(f *testing.F) {
	f.Add("abc", "abXc")
	f.Add("", "hello")
	f.Add("hello", "")
	f.Add("你好世界", "世界你好")
	f.Add("\x00\x01\xff", "a\nb")
	f.Add(strings.Repeat("x", 256), strings.Repeat("y", 256))
	f.Fuzz(func(t *testing.T, before, after string) {
		cmd := minimalEdit(before, after)
		if cmd.Kind == "none" {
			if before != after {
				t.Fatalf("minimalEdit reported no_change but %q != %q", before, after)
			}
			return
		}
		got := fzApplyEditCommand(before, cmd)
		if got != after {
			t.Fatalf("minimalEdit not lossless: %q -> %q reconstructed as %q (cmd %+v)",
				before, after, got, cmd)
		}
	})
}

// FuzzChangeInvert: Change.Invert must be involutive and exact — its whole
// reason for existing is that a forward delta must always have a precise
// backward twin, so undo can never be ambiguous.
func FuzzChangeInvert(f *testing.F) {
	f.Add("p", "b", "a")
	f.Add("", "", "")
	f.Add("x", "\x00", "\xff")
	f.Add("长路径.md", "前", "后")
	f.Fuzz(func(t *testing.T, path, before, after string) {
		c := Change{Path: path, Before: before, After: after}
		inv := c.Invert()
		if inv != c.Invert() {
			t.Fatal("Invert must be deterministic")
		}
		if inv.Path != c.Path || inv.Before != c.After || inv.After != c.Before {
			t.Fatalf("Invert swapped the wrong fields: %+v -> %+v", c, inv)
		}
		if inv.Invert() != c {
			t.Fatal("Invert must be involutive: Invert(Invert(c)) == c")
		}
	})
}
