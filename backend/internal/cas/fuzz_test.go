package cas

import (
	"bytes"
	"sort"
	"testing"
)

var fuzzNameAlphabet = []string{
	"foo", "foo.txt", "foo0", "foo-", "foo.", "foo,", "foo_", "foobar",
	"Foo", "FOO", "f", "a", "z", "A", "Z", "0", ".a", "..a", "...",
	"a b", "a\tb", "e\u0301", "é", "\u65e5", "\u65e5\u672c\u8a9e", "\u00ff", "\u0080",
	"_", "-", "~", "a\x7f", "  ",
}

func referenceSortKey(name string, kind Kind) string {
	if kind == KindDir {
		return name + "/"
	}
	return name
}

func referenceSort(entries []Entry) []Entry {
	out := append([]Entry(nil), entries...)
	sort.SliceStable(out, func(i, j int) bool {
		return referenceSortKey(out[i].Name, out[i].Kind) < referenceSortKey(out[j].Name, out[j].Kind)
	})
	return out
}

func fuzzDigest(seed byte, i int) Hash {
	h := HashOf([]byte{seed, byte(i), byte(i >> 8), byte(i >> 16)})
	if h.IsZero() {
		h[0] = 1
	}
	return h
}

func entriesFromPayload(raw []byte) []Entry {
	const (
		maxEntries   = 64
		maxNameBytes = 16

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

func fmtSlice(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, c := range b {
		if c >= ' ' && c <= '~' && c != '/' && c != '"' && c != '\\' {
			out = append(out, c)
		}
	}
	return out
}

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

		if len(tree.Entries) > 1 {
			raw2 := serializeUnchecked(reverseCopy(tree.Entries))
			if !bytes.Equal(raw2, base) {
				if _, err := ParseTreeBytes(raw2); err == nil {
					t.Fatal("parser accepted a non-canonical permutation of the same entries")
				}
			}
		}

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

func FuzzParseTreeBytesStrictness(f *testing.F) {
	seedTree := NewTree(
		Entry{Name: "foo", Kind: KindDir, Hash: HashOf([]byte("d"))},
		Entry{Name: "foo.txt", Kind: KindFile, Hash: HashOf([]byte("f"))},
	)
	f.Add(seedTree.Bytes())
	f.Add(serializeUnchecked(reverseCopy(seedTree.Entries)))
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

		if !bytes.Equal(tree.Bytes(), b) {
			t.Fatalf("parser accepted bytes it would not re-emit\n in: %q\nout: %q", b, tree.Bytes())
		}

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
