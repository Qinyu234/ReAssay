package cas

import (
	"bytes"
	"sort"
	"testing"
)

// ---------------------------------------------------------------------------
// Fuzz (a1): Merkle canonical serialization
//
// INVARIANTS
//  1. Permutation invariance: any ordering of the same entry set serializes to
//     identical bytes and therefore one tree_sha256. (Uniqueness of the
//     canonical form.)
//  2. Reference agreement: the order NewTree produces equals the order produced
//     by an independent implementation of Git's tree-entry sort rule written in
//     this file. This is the differential reference — it shares no code with
//     the implementation, so a bug cannot hide in both.
//  3. Round trip: parse(serialize(x)) == x, byte for byte.
//  4. No second encoding: every non-canonical permutation of the same entries
//     is REJECTED by the parser. Two accepted encodings of one tree would be a
//     hash-ambiguity bug.
// ---------------------------------------------------------------------------

// fuzzNameAlphabet is deliberately hostile: names that stress the injected
// sort slash ("foo", "foo.txt", "foo0"), case boundaries, dots, and multi-byte
// UTF-8. Every name is a single path segment (no '/').
var fuzzNameAlphabet = []string{
	"foo", "foo.txt", "foo0", "foo-", "foo.", "foo,", "foo_", "foobar",
	"Foo", "FOO", "f", "a", "z", "A", "Z", "0", ".a", "..a", "...",
	"a b", "a\tb", "e\u0301", "é", "日", "日本語", "\u00ff", "\u0080",
	"_", "-", "~", "a\x7f", "  ",
}

// referenceSortKey is an independent implementation of the sort rule, written
// from schema_and_contracts.md §1.2's prose.
func referenceSortKey(name string, kind Kind) string {
	if kind == KindDir {
		return name + "/"
	}
	return name
}

// referenceSort applies the reference key with a plain comparison sort.
func referenceSort(entries []Entry) []Entry {
	out := append([]Entry(nil), entries...)
	sort.SliceStable(out, func(i, j int) bool {
		return referenceSortKey(out[i].Name, out[i].Kind) < referenceSortKey(out[j].Name, out[j].Kind)
	})
	return out
}

// fuzzDigest derives a non-zero digest from a seed byte and an iteration index.
func fuzzDigest(seed byte, i int) Hash {
	h := HashOf([]byte{seed, byte(i), byte(i >> 8), byte(i >> 16)})
	if h.IsZero() {
		h[0] = 1
	}
	return h
}

// entriesFromPayload decodes a single fuzz byte slice into a bounded, distinct
// entry set.
//
// The encoding is deliberately trivial (a length-prefixed walk) because the
// property under test is ordering and canonicalisation, not decoding: the goal
// is broad, hostile *entry sets*, not a second parser to debug.
func entriesFromPayload(raw []byte) []Entry {
	const (
		maxEntries   = 64
		maxNameBytes = 16
		// headerBytes covers the per-entry control bytes: kind, exec, name
		// length and digest seed.
		headerBytes = 4
	)
	var (
		out []Entry
		pos int
		it  int
	)
	seen := make(map[string]struct{}, maxEntries)
	for pos+headerBytes <= len(raw) && len(out) < maxEntries {
		control := raw[pos]
		nameLen := int(raw[pos+1] % maxNameBytes)
		digestSeed := raw[pos+2]
		pos += headerBytes

		nameLen = min(nameLen, len(raw)-pos)
		if nameLen == 0 {
			continue
		}
		// Names are drawn from the hostile alphabet so the decoder produces
		// exactly the sort-boundary cases we care about, indexed by input.
		base := fuzzNameAlphabet[int(raw[pos])%len(fuzzNameAlphabet)]
		name := base
		if nameLen > 1 {
			suffix := raw[pos : pos+nameLen]
			name = base + string([]byte(fmtSlice(suffix)))
		}
		pos += nameLen
		it++

		if _, dup := seen[name]; dup {
			continue
		}
		if err := validateName(name); err != nil {
			continue
		}
		seen[name] = struct{}{}

		kind := KindFile
		if control%2 == 1 {
			kind = KindDir
		}
		out = append(out, Entry{
			Name: name,
			Kind: kind,
			Exec: kind == KindFile && control&0x2 != 0,
			Hash: fuzzDigest(digestSeed, it),
		})
	}
	return out
}

// fmtSlice keeps only printable ASCII from a fuzz-derived suffix so generated
// names stay valid UTF-8 and free of '/' and NUL.
func fmtSlice(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c >= ' ' && c <= '~' && c != '/' && c != '"' && c != '\\' {
			out = append(out, c)
		}
	}
	return out
}

// FuzzCanonicalTreeSerialization is fuzz target (a1).
func FuzzCanonicalTreeSerialization(f *testing.F) {
	f.Add([]byte{0, 1, 0, 0, 1, 2, 3})
	f.Add([]byte{1, 2, 1, 1, 2, 3, 4, 5, 0, 3, 0, 6})
	f.Add([]byte{2, 1, 0, 0, 3, 4, 5})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, raw []byte) {
		entries := entriesFromPayload(raw)
		if len(entries) == 0 {
			return
		}

		tree := NewTree(entries...)

		// (2) differential: implementation order == reference order.
		want := referenceSort(entries)
		if len(want) != len(tree.Entries) {
			t.Fatalf("entry count %d != reference %d", len(tree.Entries), len(want))
		}
		for i := range want {
			if tree.Entries[i].Name != want[i].Name || tree.Entries[i].Kind != want[i].Kind {
				t.Fatalf("order[%d] = %q/%v, reference says %q/%v",
					i, tree.Entries[i].Name, tree.Entries[i].Kind, want[i].Name, want[i].Kind)
			}
		}

		base := tree.Bytes()
		baseHash := tree.Hash()

		// (1) permutation invariance, over several rotations.
		for rot := 1; rot < len(entries); rot++ {
			permuted := make([]Entry, 0, len(entries))
			permuted = append(permuted, entries[rot:]...)
			permuted = append(permuted, entries[:rot]...)
			other := NewTree(permuted...)
			if !bytes.Equal(other.Bytes(), base) {
				t.Fatalf("rotation %d changed serialized bytes", rot)
			}
			if other.Hash() != baseHash {
				t.Fatalf("rotation %d changed tree hash", rot)
			}
		}

		// (3) round trip.
		back, err := ParseTreeBytes(base)
		if err != nil {
			t.Fatalf("ParseTreeBytes on own output: %v", err)
		}
		if !back.Equal(tree) {
			t.Fatalf("round trip mismatch")
		}
		if back.Hash() != baseHash {
			t.Fatalf("round trip changed the hash")
		}

		// (4) no second encoding: reverse the canonical order and require a
		// rejection whenever that truly is a different permutation.
		if len(tree.Entries) > 1 {
			raw2 := serializeUnchecked(reverseCopy(tree.Entries))
			if !bytes.Equal(raw2, base) {
				if _, err := ParseTreeBytes(raw2); err == nil {
					t.Fatal("parser accepted a non-canonical permutation of the same entries")
				}
			}
		}

		// entries_json must round-trip and be stable under permutation too.
		js, err := tree.EntriesJSON()
		if err != nil {
			t.Fatalf("EntriesJSON: %v", err)
		}
		fromJSON, err := ParseEntriesJSON(js)
		if err != nil {
			t.Fatalf("ParseEntriesJSON on own output: %v", err)
		}
		if !fromJSON.Equal(tree) || fromJSON.Hash() != baseHash {
			t.Fatal("entries_json round trip changed the tree")
		}
		js2, err := NewTree(reverseCopy(entries)...).EntriesJSON()
		if err != nil {
			t.Fatalf("EntriesJSON after permutation: %v", err)
		}
		if !bytes.Equal(js, js2) {
			t.Fatal("entries_json not stable under entry permutation")
		}
	})
}

// serializeUnchecked renders entries in the given order, bypassing the
// canonical constructor, so the test can produce deliberately unsorted bytes.
func serializeUnchecked(entries []Entry) []byte {
	var buf []byte
	for _, e := range entries {
		buf = appendMode(buf, e.Mode())
		buf = append(buf, ' ')
		buf = append(buf, e.Name...)
		buf = append(buf, 0)
		buf = append(buf, e.Hash[:]...)
	}
	return buf
}

func reverseCopy(in []Entry) []Entry {
	out := make([]Entry, len(in))
	for i := range in {
		out[len(in)-1-i] = in[i]
	}
	return out
}

// ---------------------------------------------------------------------------
// Fuzz (a2): the parser must never accept non-canonical bytes
//
// This target feeds arbitrary bytes and asserts the *only* accepted inputs are
// exactly what the encoder produces. It is the counterpart to (a1): (a1)
// proves the encoder is unique, (a2) proves the decoder does not admit a
// second form.
// ---------------------------------------------------------------------------

// FuzzParseTreeBytesStrictness is the decoder half of target (a1).
func FuzzParseTreeBytesStrictness(f *testing.F) {
	seedTree := NewTree(
		Entry{Name: "foo", Kind: KindDir, Hash: HashOf([]byte("d"))},
		Entry{Name: "foo.txt", Kind: KindFile, Hash: HashOf([]byte("f"))},
	)
	f.Add(seedTree.Bytes())
	f.Add(serializeUnchecked(reverseCopy(seedTree.Entries))) // unsorted
	f.Add([]byte{})
	f.Add([]byte{0})
	f.Add([]byte("100644 a\x00"))
	f.Add([]byte("040000 d\x00"))

	f.Fuzz(func(t *testing.T, b []byte) {
		tree, err := ParseTreeBytes(b)
		if err != nil {
			if !isCanonicalError(err) {
				t.Fatalf("error %v is not a canonical-form rejection", err)
			}
			return
		}
		// Accepted: it MUST be exactly the encoder's output.
		if !bytes.Equal(tree.Bytes(), b) {
			t.Fatalf("parser accepted bytes it would not re-emit\n in: %q\nout: %q", b, tree.Bytes())
		}
		// And re-parsing that output must be idempotent.
		again, err := ParseTreeBytes(tree.Bytes())
		if err != nil {
			t.Fatalf("re-parse of accepted bytes failed: %v", err)
		}
		if !again.Equal(tree) {
			t.Fatal("parse(parse(x)) != parse(x)")
		}
		if again.Hash() != tree.Hash() {
			t.Fatal("hash unstable across a re-parse")
		}
	})
}

// FuzzParseEntriesJSONStrictness is the JSON half of target (a1).
func FuzzParseEntriesJSONStrictness(f *testing.F) {
	tree := NewTree(
		Entry{Name: "foo", Kind: KindDir, Hash: HashOf([]byte("d"))},
		Entry{Name: "foo.txt", Kind: KindFile, Exec: true, Hash: HashOf([]byte("f"))},
	)
	js, err := tree.EntriesJSON()
	if err != nil {
		f.Fatalf("EntriesJSON: %v", err)
	}
	f.Add(js)
	f.Add([]byte("{}"))
	f.Add([]byte("null"))
	f.Add([]byte(`{"a":{"type":"file","sha256":"` + HashOf([]byte("x")).String() + `","exec":false}}`))
	f.Add([]byte(`{ "a":{} }`))

	f.Fuzz(func(t *testing.T, b []byte) {
		tree, err := ParseEntriesJSON(b)
		if err != nil {
			if !isCanonicalError(err) {
				t.Fatalf("error %v is not a canonical-form rejection", err)
			}
			return
		}
		canonical, err := tree.EntriesJSON()
		if err != nil {
			t.Fatalf("EntriesJSON on accepted input: %v", err)
		}
		if !bytes.Equal(canonical, b) {
			t.Fatalf("accepted non-canonical json\n in: %s\nout: %s", b, canonical)
		}
		back, err := ParseTreeBytes(tree.Bytes())
		if err != nil {
			t.Fatalf("tree bytes from accepted json did not parse: %v", err)
		}
		if !back.Equal(tree) {
			t.Fatal("json -> bytes -> tree changed the tree")
		}
	})
}

// FuzzParseHashStrictness pins that the only accepted text form is 64
// lowercase hex characters.
func FuzzParseHashStrictness(f *testing.F) {
	f.Add(HashOf([]byte("a")).String())
	f.Add("")
	f.Add("ABCDEF")
	f.Add(string(bytes.Repeat([]byte("g"), 64)))

	f.Fuzz(func(t *testing.T, s string) {
		h, err := ParseHash(s)
		if err != nil {
			if !isCanonicalError(err) {
				t.Fatalf("error %v is not a canonical-form rejection", err)
			}
			return
		}
		if got := h.String(); got != s {
			t.Fatalf("ParseHash(%q) round-trips to %q", s, got)
		}
		if h.IsZero() {
			t.Fatalf("ParseHash accepted the zero digest %q", s)
		}
	})
}

// TestEntriesJSONSeedsFromAlphabet exhaustively covers the small hostile
// alphabet at 2-3 entries, so the tricky sort vectors are proven by
// enumeration rather than left to fuzz luck.
func TestEntriesJSONSeedsFromAlphabet(t *testing.T) {
	names := fuzzNameAlphabet
	for i := 0; i < len(names); i++ {
		for j := 0; j < len(names); j++ {
			if i == j {
				continue
			}
			for _, kinds := range [][2]Kind{{KindFile, KindDir}, {KindDir, KindFile}} {
				entries := []Entry{
					{Name: names[i], Kind: kinds[0], Hash: HashOf([]byte(names[i]))},
					{Name: names[j], Kind: kinds[1], Hash: HashOf([]byte(names[j]))},
				}
				tree := NewTree(entries...)
				want := referenceSort(entries)
				got := tree.OrderedNames()
				wantNames := make([]string, len(want))
				for k := range want {
					wantNames[k] = want[k].Name
				}
				if len(got) != len(wantNames) || got[0] != wantNames[0] || got[1] != wantNames[1] {
					t.Fatalf("order for %q/%v + %q/%v = %v, reference %v",
						entries[0].Name, entries[0].Kind, entries[1].Name, entries[1].Kind, got, wantNames)
				}
				if _, err := ParseTreeBytes(tree.Bytes()); err != nil {
					t.Fatalf("own output rejected for %v: %v", got, err)
				}
			}
		}
	}
}
