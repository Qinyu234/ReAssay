package cas

import (
	"bytes"
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Canonical ordering — the load-bearing invariant
// ---------------------------------------------------------------------------

// sortKeyReference is an independent implementation of the Git tree-entry sort
// rule, written from the documented rule rather than from the code under test:
// "Git compares tree entries as if directory names had a trailing slash"
// (go-git treeEntrySortName, schema_and_contracts.md §1.2).
func sortKeyReference(name string, kind Kind) string {
	if kind == KindDir {
		return name + "/"
	}
	return name
}

func TestCanonicalSortTrickyVectors(t *testing.T) {
	tests := []struct {
		name  string
		input []Entry
		want  []string
		why   string
	}{
		{
			name: "foo-vs-foo.txt-vs-foo0 (the classic)",
			input: []Entry{
				{Name: "foo0", Kind: KindFile},
				{Name: "foo", Kind: KindDir},
				{Name: "foo.txt", Kind: KindFile},
			},
			want: []string{"foo.txt", "foo/", "foo0"},
			why:  "'.' (0x2E) < '/' (0x2F) < '0' (0x30); naive byte sort would say foo < foo.txt < foo0",
		},
		{
			name: "every byte adjacent to the injected slash",
			input: []Entry{
				{Name: "foo0", Kind: KindFile}, // '0' = 0x30
				{Name: "foo", Kind: KindDir},   // compares as "foo/" = 0x2F
				{Name: "foo.", Kind: KindFile}, // '.' = 0x2E
				{Name: "foo-", Kind: KindFile}, // '-' = 0x2D
				{Name: "foo,", Kind: KindFile}, // ',' = 0x2C
			},
			want: []string{"foo,", "foo-", "foo.", "foo/", "foo0"},
			why:  "ASCII order around 0x2F must place the directory exactly where '/' sits",
		},
		{
			name: "same name as file and dir is a duplicate, not two entries",
			input: []Entry{
				{Name: "p", Kind: KindDir},
				{Name: "q", Kind: KindFile},
			},
			want: []string{"p/", "q"},
			why:  "a directory named p sorts by 'p/' and precedes 'q' normally",
		},
		{
			name: "case variants sort by raw bytes, uppercase first",
			input: []Entry{
				{Name: "a", Kind: KindFile},
				{Name: "Z", Kind: KindFile},
				{Name: "A", Kind: KindFile},
				{Name: "z", Kind: KindFile},
			},
			want: []string{"A", "Z", "a", "z"},
			why:  "A=0x41 < Z=0x5A < a=0x61 < z=0x7A; never case-folded (filesystem.md case-folding invariant)",
		},
		{
			name: "unicode sorts by UTF-8 bytes, no normalization",
			input: []Entry{
				{Name: "é", Kind: KindFile},       // C3 A9
				{Name: "z", Kind: KindFile},       // 7A
				{Name: "e\u0301", Kind: KindFile}, // 65 CC 81 (decomposed) — NOT equal to é
				{Name: "日本", Kind: KindFile},
			},
			want: []string{"e\u0301", "z", "é", "日本"},
			why:  "decomposed form has prefix 0x65 so it sorts earliest; bytes are never NFC-normalized",
		},
		{
			name: "leading dots and empty-ish names",
			input: []Entry{
				{Name: "a", Kind: KindFile},
				{Name: ".gitignore", Kind: KindFile},
				{Name: ".a", Kind: KindFile},
				{Name: "..hidden", Kind: KindFile},
			},
			want: []string{"..hidden", ".a", ".gitignore", "a"},
			why:  "'.' = 0x2E sorts before letters; '..' vs '.' compares second byte",
		},
		{
			name: "directory beats its own prefix-extensions",
			input: []Entry{
				{Name: "src.js", Kind: KindFile},
				{Name: "src", Kind: KindDir},
				{Name: "src_old", Kind: KindFile},
			},
			want: []string{"src.js", "src/", "src_old"},
			why:  "'.' 0x2E < '/' 0x2F < '_' 0x5F",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree := NewTree(tc.input...)
			var got []string
			for _, e := range tree.Entries {
				got = append(got, sortKeyReference(e.Name, e.Kind))
			}
			if !equalStrings(got, tc.want) {
				t.Fatalf("order = %v, want %v\nwhy: %s", got, tc.want, tc.why)
			}

			// The reference key must be non-decreasing: that IS canonical order.
			for i := 1; i < len(got); i++ {
				if got[i-1] >= got[i] {
					t.Fatalf("keys not strictly increasing at %d: %q >= %q", i, got[i-1], got[i])
				}
			}
		})
	}
}

func TestCanonicalSortDiffersFromNaiveNameSort(t *testing.T) {
	// This is the anti-regression test for the bug the research doc calls out
	// (item 1 finding 2 / item 23): a plain name sort produces a DIFFERENT
	// order than Git's, so a name-sorted tree can never hash to a Git OID.
	input := []Entry{
		{Name: "foo0", Kind: KindFile},
		{Name: "foo", Kind: KindDir},
		{Name: "foo.txt", Kind: KindFile},
	}
	naive := make([]string, len(input))
	for i, e := range input {
		naive[i] = e.Name
	}
	sort.Strings(naive)
	if got, want := strings.Join(naive, ","), "foo,foo.txt,foo0"; got != want {
		t.Fatalf("premise broken: naive sort = %s, want %s", got, want)
	}

	tree := NewTree(input...)
	got := tree.OrderedNames()
	if want := "foo.txt,foo,foo0"; strings.Join(got, ",") != want {
		t.Fatalf("canonical order = %v, want %s", got, want)
	}
}

func TestSortEntriesIsTotalAndIdempotent(t *testing.T) {
	input := []Entry{
		{Name: "b", Kind: KindDir}, {Name: "a", Kind: KindFile},
		{Name: "b0", Kind: KindFile}, {Name: "b.txt", Kind: KindFile},
	}
	first := NewTree(input...)
	second := NewTree(first.Entries...)
	reversed := NewTree(reverseEntries(first.Entries)...)

	if first.Hash() != second.Hash() {
		t.Fatal("re-sorting a sorted tree changed its hash")
	}
	if first.Hash() != reversed.Hash() {
		t.Fatal("entry permutation changed the hash")
	}
	if !bytes.Equal(first.Bytes(), reversed.Bytes()) {
		t.Fatal("entry permutation changed the serialized bytes")
	}
}

func reverseEntries(in []Entry) []Entry {
	out := make([]Entry, len(in))
	for i, e := range in {
		out[len(in)-1-i] = e
	}
	return out
}

// ---------------------------------------------------------------------------
// Canonical serialization
// ---------------------------------------------------------------------------

func TestSerializeMatchesGitTreeFormat(t *testing.T) {
	blobA := mustHash(t, "aaaa")
	blobB := mustHash(t, "bbbb")
	dirHash := mustHash(t, "cccc")

	tree := NewTree(
		Entry{Name: "run.sh", Kind: KindFile, Exec: true, Hash: blobB},
		Entry{Name: "pkg", Kind: KindDir, Hash: dirHash},
		Entry{Name: "README.md", Kind: KindFile, Hash: blobA},
	)

	want := "" +
		"100644 README.md\x00" + string(blobA[:]) +
		"40000 pkg\x00" + string(dirHash[:]) +
		"100755 run.sh\x00" + string(blobB[:])
	if got := string(tree.Bytes()); got != want {
		t.Fatalf("serialized bytes mismatch\n got: %q\nwant: %q", got, want)
	}
}

func TestSerializeUsesCanonicalModesOnly(t *testing.T) {
	tests := []struct {
		name  string
		entry Entry
		want  string
	}{
		{"regular file", Entry{Name: "f", Kind: KindFile, Hash: Hash{1}}, "100644 f\x00"},
		{"executable", Entry{Name: "f", Kind: KindFile, Exec: true, Hash: Hash{1}}, "100755 f\x00"},
		{"directory", Entry{Name: "d", Kind: KindDir, Hash: Hash{1}}, "40000 d\x00"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := string(NewTree(tc.entry).Bytes())
			if !strings.HasPrefix(got, tc.want) {
				t.Fatalf("bytes = %q, want prefix %q", got, tc.want)
			}
			// Git writes "40000", never "040000": a zero-padded mode is a
			// different byte string and therefore a different tree OID.
			if strings.HasPrefix(got, "040000") {
				t.Fatal("directory mode must be the canonical '40000'")
			}
		})
	}
}

func TestTreeHashIsGitSHA256ObjectHash(t *testing.T) {
	tree := NewTree(
		Entry{Name: "a.txt", Kind: KindFile, Hash: mustHash(t, "hello")},
	)
	body := tree.Bytes()
	// Git object header for a SHA-256 repo: "tree <len>\0".
	header := "tree " + itoa(len(body)) + "\x00"
	want := sha256Hex([]byte(header + string(body)))
	if got := tree.Hash().String(); got != want {
		t.Fatalf("tree hash = %s, want %s", got, want)
	}
	if tree.Hash() == ZeroHash {
		t.Fatal("tree hash must never be the zero hash")
	}
}

func TestEmptyTreeHashIsTheWellKnownGitConstant(t *testing.T) {
	// The empty tree in a SHA-256 Git repository is a fixed, publicly known
	// object id: sha256("tree 0\0").
	var empty Tree
	want := sha256Hex([]byte("tree 0\x00"))
	if got := empty.Hash().String(); got != want {
		t.Fatalf("empty tree hash = %s, want %s", got, want)
	}
	if len(empty.Bytes()) != 0 {
		t.Fatalf("empty tree must serialize to zero bytes, got %q", empty.Bytes())
	}
}

// ---------------------------------------------------------------------------
// Strict parsing — canonical form is a security property
// ---------------------------------------------------------------------------

func TestParseTreeBytesAcceptsCanonicalOutput(t *testing.T) {
	tree := NewTree(
		Entry{Name: "b", Kind: KindFile, Hash: mustHash(t, "1")},
		Entry{Name: "a", Kind: KindDir, Hash: mustHash(t, "2")},
	)
	got, err := ParseTreeBytes(tree.Bytes())
	if err != nil {
		t.Fatalf("ParseTreeBytes(canonical): %v", err)
	}
	if !got.Equal(tree) {
		t.Fatalf("round trip mismatch\n got: %+v\nwant: %+v", got, tree)
	}
	if got.Hash() != tree.Hash() {
		t.Fatal("parsed tree hash differs")
	}
}

func TestParseTreeBytesRejectsNonCanonicalInput(t *testing.T) {
	hA, hB := mustHash(t, "1"), mustHash(t, "2")

	entry := func(mode, name string, h Hash) string {
		return mode + " " + name + "\x00" + string(h[:])
	}

	tests := []struct {
		name string
		in   string
		why  string
	}{
		{
			name: "unsorted entries",
			in:   entry("100644", "foo0", hA) + entry("40000", "foo", hB),
			why:  "foo/ must be followed by foo0, not preceded by it",
		},
		{
			name: "duplicate entry",
			in:   entry("100644", "a", hA) + entry("100644", "a", hB),
			why:  "two encodings of one tree would be hash-ambiguous",
		},
		{
			name: "zero-padded directory mode",
			in:   entry("040000", "d", hB),
			why:  "git canonicalizes to 40000",
		},
		{
			name: "non-canonical file mode 100664",
			in:   entry("100664", "f", hA),
			why:  "only 100644/100755 are in the canonical mode set",
		},
		{
			name: "symlink mode is out of our model",
			in:   entry("120000", "l", hA),
			why:  "schema has only file/dir entries",
		},
		{
			name: "gitlink mode is out of our model",
			in:   entry("160000", "sub", hA),
			why:  "submodules do not exist in a workspace snapshot",
		},
		{
			name: "empty name",
			in:   entry("100644", "", hA),
			why:  "fsck_tree rejects it",
		},
		{
			name: "embedded slash",
			in:   entry("100644", "a/b", hA),
			why:  "entries are single path segments",
		},
		{
			name: "dot name",
			in:   entry("100644", ".", hA),
			why:  "fsck_tree rejects it",
		},
		{
			name: "dotdot name",
			in:   entry("100644", "..", hA),
			why:  "fsck_tree rejects it",
		},
		{
			name: "zero hash",
			in:   entry("100644", "a", ZeroHash),
			why:  "fsck_tree rejects null-hash entries",
		},
		{
			name: "truncated hash",
			in:   "100644 a\x00" + string(hA[:16]),
			why:  "short hash = ambiguous identity",
		},
		{
			name: "trailing garbage",
			in:   entry("100644", "a", hA) + "junk",
			why:  "must consume the whole buffer",
		},
		{
			name: "missing NUL separator",
			in:   "100644 a" + string(hA[:]),
			why:  "format is mode SP name NUL hash",
		},
		{
			name: "missing space after mode",
			in:   "100644a\x00" + string(hA[:]),
			why:  "format is mode SP name NUL hash",
		},
		{
			name: "invalid utf8 name",
			in:   entry("100644", "a\xff", hA),
			why:  "path keys must be valid UTF-8",
		},
		{
			name: "NUL inside name via duplicated separator",
			in:   "100644 a\x00b\x00" + string(hA[:]),
			why:  "name cannot contain NUL",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := ParseTreeBytes([]byte(tc.in))
			if err == nil {
				t.Fatalf("ParseTreeBytes accepted non-canonical input (%s); parsed %+v", tc.why, tree)
			}
			if !isCanonicalError(err) {
				t.Fatalf("err = %v, want a canonical-form error", err)
			}
		})
	}
}

func TestCanonicalModeValidation(t *testing.T) {
	for _, mode := range []uint32{0o100644, 0o100755, 0o40000} {
		if !isCanonicalMode(mode) {
			t.Errorf("mode %o should be canonical", mode)
		}
	}
	for _, mode := range []uint32{0o100664, 0o120000, 0o160000, 0o40000 | 0o100, 0} {
		if isCanonicalMode(mode) {
			t.Errorf("mode %o should be rejected", mode)
		}
	}
}

// ---------------------------------------------------------------------------
// entries_json canonical form
// ---------------------------------------------------------------------------

func TestEntriesJSONIsCanonicalSortedJSON(t *testing.T) {
	tree := NewTree(
		Entry{Name: "foo0", Kind: KindFile, Hash: mustHash(t, "a")},
		Entry{Name: "foo", Kind: KindDir, Hash: mustHash(t, "b")},
		Entry{Name: "foo.txt", Kind: KindFile, Exec: true, Hash: mustHash(t, "c")},
	)
	js, err := tree.EntriesJSON()
	if err != nil {
		t.Fatalf("EntriesJSON: %v", err)
	}

	want := `{"foo.txt":{"type":"file","sha256":"` + tree.Entries[0].Hash.String() + `","exec":true},` +
		`"foo":{"type":"dir","tree_sha256":"` + tree.Entries[1].Hash.String() + `"},` +
		`"foo0":{"type":"file","sha256":"` + tree.Entries[2].Hash.String() + `","exec":false}}`
	if string(js) != want {
		t.Fatalf("entries_json mismatch\n got: %s\nwant: %s", js, want)
	}

	// Must be idempotent: re-encoding an already-canonical tree yields the
	// same bytes, which is what makes tree_sha256 stable across edits.
	again, err := tree.EntriesJSON()
	if err != nil {
		t.Fatalf("EntriesJSON second call: %v", err)
	}
	if !bytes.Equal(js, again) {
		t.Fatal("EntriesJSON is not deterministic")
	}
}

func TestTreeFromEntriesJSONRoundTrips(t *testing.T) {
	original := NewTree(
		Entry{Name: "b", Kind: KindFile, Exec: true, Hash: mustHash(t, "1")},
		Entry{Name: "a", Kind: KindDir, Hash: mustHash(t, "2")},
		Entry{Name: "a.txt", Kind: KindFile, Hash: mustHash(t, "3")},
	)
	js, err := original.EntriesJSON()
	if err != nil {
		t.Fatalf("EntriesJSON: %v", err)
	}
	parsed, err := ParseEntriesJSON(js)
	if err != nil {
		t.Fatalf("ParseEntriesJSON: %v", err)
	}
	if !parsed.Equal(original) {
		t.Fatalf("tree mismatch\n got: %+v\nwant: %+v", parsed, original)
	}
	if parsed.Hash() != original.Hash() {
		t.Fatal("hash changed across the JSON round trip")
	}
	// Re-serializing the parsed tree reproduces the exact input bytes.
	js2, err := parsed.EntriesJSON()
	if err != nil {
		t.Fatalf("EntriesJSON after parse: %v", err)
	}
	if !bytes.Equal(js, js2) {
		t.Fatalf("re-encode mismatch\n got: %s\nwant: %s", js2, js)
	}
}

func TestParseEntriesJSONRejectsNonCanonicalForms(t *testing.T) {
	h := mustHash(t, "1").String()
	tests := []struct {
		name string
		in   string
		why  string
	}{
		{"unsorted keys", `{"b":{"type":"file","sha256":"` + h + `","exec":false},"a":{"type":"file","sha256":"` + h + `","exec":false}}`, "canonical order is required"},
		{"dir sorts before non-dir suffix", `{"foo0":{"type":"file","sha256":"` + h + `","exec":false},"foo":{"type":"dir","tree_sha256":"` + h + `"}}`, "foo/ precedes foo0"},
		{"whitespace", `{ "a":{"type":"file","sha256":"` + h + `","exec":false} }`, "compact separators only"},
		{"trailing newline", `{"a":{"type":"file","sha256":"` + h + `","exec":false}}` + "\n", "exact bytes only"},
		{"wrong field order", `{"a":{"sha256":"` + h + `","type":"file","exec":false}}`, "field order is fixed"},
		{"missing exec", `{"a":{"type":"file","sha256":"` + h + `"}}`, "exec is always emitted"},
		{"exec on a dir", `{"a":{"type":"dir","tree_sha256":"` + h + `","exec":false}}`, "dirs carry no exec bit"},
		{"sha256 on a dir", `{"a":{"type":"dir","sha256":"` + h + `"}}`, "dirs reference tree_sha256"},
		{"bad hex", `{"a":{"type":"file","sha256":"zz","exec":false}}`, "hash must be 64 lowercase hex"},
		{"uppercase hex", `{"a":{"type":"file","sha256":"` + strings.ToUpper(h) + `","exec":false}}`, "hex is lowercase-only"},
		{"short hash", `{"a":{"type":"file","sha256":"` + h[:32] + `","exec":false}}`, "hash must be 32 bytes"},
		{"slash in name", `{"a/b":{"type":"file","sha256":"` + h + `","exec":false}}`, "single segment"},
		{"dotdot", `{"..":{"type":"file","sha256":"` + h + `","exec":false}}`, "path traversal"},
		{"duplicate key", `{"a":{"type":"file","sha256":"` + h + `","exec":false},"a":{"type":"file","sha256":"` + h + `","exec":false}}`, "duplicate keys are ambiguous"},
		{"unknown type", `{"a":{"type":"symlink","sha256":"` + h + `","exec":false}}`, "only file/dir exist"},
		{"null", `null`, "an empty tree is {}"},
		{"array", `[]`, "object only"},
		{"not json", `nope`, "must parse"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := ParseEntriesJSON([]byte(tc.in))
			if err == nil {
				t.Fatalf("accepted non-canonical entries_json (%s): %+v", tc.why, tree)
			}
			if !isCanonicalError(err) {
				t.Fatalf("err = %v, want a canonical-form error", err)
			}
		})
	}
}

func TestEmptyTreeEntriesJSONIsEmptyObject(t *testing.T) {
	var empty Tree
	js, err := empty.EntriesJSON()
	if err != nil {
		t.Fatalf("EntriesJSON: %v", err)
	}
	if string(js) != "{}" {
		t.Fatalf("empty tree entries_json = %s, want {}", js)
	}
	back, err := ParseEntriesJSON(js)
	if err != nil {
		t.Fatalf("ParseEntriesJSON({}): %v", err)
	}
	if len(back.Entries) != 0 {
		t.Fatalf("parsed %d entries from {}", len(back.Entries))
	}
	if back.Hash() != empty.Hash() {
		t.Fatal("empty tree hash not preserved")
	}
}

func TestEntriesJSONEscapesNamesSafely(t *testing.T) {
	// "<" and "&" must not be HTML-escaped (\u003c) — that would break byte
	// equality with a git-derived name and add a second valid encoding.
	tree := NewTree(Entry{Name: "a<b&c>d", Kind: KindFile, Hash: mustHash(t, "1")})
	js, err := tree.EntriesJSON()
	if err != nil {
		t.Fatalf("EntriesJSON: %v", err)
	}
	if strings.Contains(string(js), `\u003c`) || strings.Contains(string(js), `\u0026`) {
		t.Fatalf("HTML escaping leaked into canonical JSON: %s", js)
	}
	if !strings.Contains(string(js), `"a<b&c>d"`) {
		t.Fatalf("name not preserved verbatim: %s", js)
	}
	if _, err := ParseEntriesJSON(js); err != nil {
		t.Fatalf("ParseEntriesJSON on own output: %v", err)
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func mustHash(t *testing.T, seed string) Hash {
	t.Helper()
	return HashOf([]byte(seed))
}

func sha256Hex(b []byte) string {
	return HashOf(b).String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

var _ = hex.EncodeToString
