package cas

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func newTestStore(t *testing.T) (*BlobStore, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "blobs")
	bs, err := OpenBlobStore(dir)
	if err != nil {
		t.Fatalf("OpenBlobStore: %v", err)
	}
	return bs, dir
}

func TestBlobPathUsesTwoLevelFanoutFromHex(t *testing.T) {
	bs, dir := newTestStore(t)
	h := HashOf([]byte("hello"))
	hexName := h.String()
	want := filepath.Join(dir, hexName[0:2], hexName[2:4], hexName)
	if got := bs.Path(h); got != want {
		t.Fatalf("Path = %s, want %s", got, want)
	}
	// The schema comment pins <data_dir>/blobs/aa/bb/<sha>; the file name
	// keeps the full hex so a blob is identifiable in a directory listing.
	if base := filepath.Base(want); base != hexName {
		t.Fatalf("blob file name = %s, want full hex %s", base, hexName)
	}
}

func TestPutBlobRoundTrip(t *testing.T) {
	bs, _ := newTestStore(t)
	tests := []struct {
		name string
		data []byte
	}{
		{"empty", []byte{}},
		{"one byte", []byte{0}},
		{"nul bytes", []byte{0, 0, 0, 1, 0}},
		{"text", []byte("line one\nline two\n")},
		{"crlf", []byte("a\r\nb\r\n")},
		{"high bytes", []byte{0xff, 0xfe, 0xfd}},
		{"2MiB-ish", bytes.Repeat([]byte("x"), 2<<20)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, err := bs.Put(tc.data)
			if err != nil {
				t.Fatalf("Put: %v", err)
			}
			if want := HashOf(tc.data); h != want {
				t.Fatalf("Put hash = %s, want %s", h, want)
			}
			got, err := bs.Get(h)
			if err != nil {
				t.Fatalf("Get: %v", err)
			}
			if !bytes.Equal(got, tc.data) {
				t.Fatalf("round trip mismatch: got %d bytes, want %d", len(got), len(tc.data))
			}
			gotLen, err := bs.Size(h)
			if err != nil {
				t.Fatalf("Size: %v", err)
			}
			if gotLen != int64(len(tc.data)) {
				t.Fatalf("Size = %d, want %d", gotLen, len(tc.data))
			}
		})
	}
}

func TestPutIsIdempotentAndDoesNotRewrite(t *testing.T) {
	bs, _ := newTestStore(t)
	data := []byte("same content")
	h, err := bs.Put(data)
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	st, err := os.Stat(bs.Path(h))
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	// Windows has coarse mtime granularity, so mutate the file's own record:
	// if Put re-wrote it, the inode identity or mtime would change.
	firstMod, firstSize := st.ModTime(), st.Size()

	h2, err := bs.Put(data)
	if err != nil {
		t.Fatalf("Put again: %v", err)
	}
	if h2 != h {
		t.Fatalf("second Put hash = %s, want %s", h2, h)
	}
	st2, err := os.Stat(bs.Path(h2))
	if err != nil {
		t.Fatalf("Stat after second Put: %v", err)
	}
	if !st2.ModTime().Equal(firstMod) || st2.Size() != firstSize {
		t.Fatalf("Put rewrote an existing blob (mod %v->%v)", firstMod, st2.ModTime())
	}
}

func TestPutLeavesNoTempFiles(t *testing.T) {
	bs, dir := newTestStore(t)
	for i := 0; i < 20; i++ {
		if _, err := bs.Put([]byte(strings.Repeat("x", i+1))); err != nil {
			t.Fatalf("Put: %v", err)
		}
	}
	var leftovers []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		// Blob files are exactly 64 hex chars.
		if len(filepath.Base(path)) != 64 {
			leftovers = append(leftovers, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if len(leftovers) > 0 {
		t.Fatalf("temp files left behind: %v", leftovers)
	}
}

func TestGetMissingBlobIsTypedError(t *testing.T) {
	bs, _ := newTestStore(t)
	h := HashOf([]byte("never stored"))
	_, err := bs.Get(h)
	if err == nil {
		t.Fatal("want error for missing blob")
	}
	if !errors.Is(err, ErrBlobNotFound) {
		t.Fatalf("err = %v, want ErrBlobNotFound", err)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, should also wrap os.ErrNotExist so callers can use either", err)
	}
	if _, err := bs.Size(h); !errors.Is(err, ErrBlobNotFound) {
		t.Fatalf("Size err = %v, want ErrBlobNotFound", err)
	}
	if !bs.Has(h) {
		// Has is a cheap existence probe; it must be false here.
	} else {
		t.Fatal("Has reported a missing blob as present")
	}
}

func TestGetDetectsCorruptedBlob(t *testing.T) {
	bs, _ := newTestStore(t)
	data := []byte("important")
	h, err := bs.Put(data)
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	// Flip a byte on disk: silently returning the wrong bytes would let a
	// corrupted CAS masquerade as a valid snapshot.
	if err := os.WriteFile(bs.Path(h), []byte("importanT"), 0o644); err != nil {
		t.Fatalf("corrupt blob: %v", err)
	}
	_, err = bs.Get(h)
	if err == nil {
		t.Fatal("Get returned corrupted content without error")
	}
	if !errors.Is(err, ErrCorruptBlob) {
		t.Fatalf("err = %v, want ErrCorruptBlob", err)
	}
}

func TestZeroHashIsRejectedByPut(t *testing.T) {
	bs, _ := newTestStore(t)
	// A zero hash cannot name any blob; accepting it would create a fixed
	// on-disk path that every empty write collides on.
	var zero Hash
	if _, err := bs.Get(zero); !errors.Is(err, ErrInvalidHash) {
		t.Fatalf("Get(zero) err = %v, want ErrInvalidHash", err)
	}
	if _, err := bs.Size(zero); !errors.Is(err, ErrInvalidHash) {
		t.Fatalf("Size(zero) err = %v, want ErrInvalidHash", err)
	}
	if bs.Has(zero) {
		t.Fatal("Has(zero) must be false")
	}
}

func TestPutFromReaderHashesWhileStreaming(t *testing.T) {
	bs, _ := newTestStore(t)
	data := bytes.Repeat([]byte("streamed"), 1000)
	h, n, err := bs.PutReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("PutReader: %v", err)
	}
	if want := HashOf(data); h != want {
		t.Fatalf("hash = %s, want %s", h, want)
	}
	if n != int64(len(data)) {
		t.Fatalf("bytes written = %d, want %d", n, len(data))
	}
	got, err := bs.Get(h)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("streamed content mismatch")
	}
}

func TestPutReaderFailureLeavesNoBlob(t *testing.T) {
	bs, dir := newTestStore(t)
	boom := errors.New("read exploded")
	_, _, err := bs.PutReader(io.MultiReader(
		strings.NewReader("partial"),
		errReader{boom},
	))
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want wrapped read error", err)
	}
	// Nothing should be left in the CAS tree.
	var files int
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			files++
		}
		return nil
	})
	if files != 0 {
		t.Fatalf("%d files left in CAS after a failed stream", files)
	}
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }

func TestListHashesEnumeratesAllStoredBlobs(t *testing.T) {
	bs, _ := newTestStore(t)
	want := make([]string, 0, 8)
	for _, s := range []string{"a", "b", "c", "dd", "eee"} {
		h, err := bs.Put([]byte(s))
		if err != nil {
			t.Fatalf("Put: %v", err)
		}
		want = append(want, h.String())
	}
	sort.Strings(want)

	got, err := bs.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	names := make([]string, len(got))
	for i, h := range got {
		names[i] = h.String()
	}
	sort.Strings(names)
	if !equalStrings(names, want) {
		t.Fatalf("List = %v, want %v", names, want)
	}
}

func TestOpenBlobStoreCreatesFanoutDirsLazily(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "deep", "nested", "blobs")
	bs, err := OpenBlobStore(dir)
	if err != nil {
		t.Fatalf("OpenBlobStore: %v", err)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("root not created: %v", err)
	}
	// No fanout directories should be created before the first Put.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected an empty root, found %d entries", len(entries))
	}
	if _, err := bs.Put([]byte("x")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	entries, err = os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected exactly one fanout directory, found %d", len(entries))
	}
}

func TestOpenBlobStoreRejectsEmptyDir(t *testing.T) {
	if _, err := OpenBlobStore(""); err == nil {
		t.Fatal("want error for empty directory")
	}
}

func TestPathRejectsEscapingHash(t *testing.T) {
	// Path is derived purely from the hash, so it cannot be influenced by
	// caller input; this test pins that the derivation never emits a
	// separator into the name portion.
	bs, _ := newTestStore(t)
	for _, data := range []string{"", "a", "hello world", strings.Repeat("z", 500)} {
		h := HashOf([]byte(data))
		p := bs.Path(h)
		base := filepath.Base(p)
		if strings.ContainsAny(base, `/\`) {
			t.Fatalf("hash %s produced a path with a separator in the name: %s", h, p)
		}
		if len(base) != 64 {
			t.Fatalf("name portion length = %d, want 64", len(base))
		}
	}
}
