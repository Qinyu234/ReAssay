package file

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestNewIsImmutableCopyAndSHA256(t *testing.T) {
	src := []byte("hello")
	f := New(src)
	src[0] = 'X'
	if string(f.Data) != "hello" {
		t.Fatalf("input mutation changed File: %q", string(f.Data))
	}
	got := f.Bytes()
	got[0] = 'Y'
	if string(f.Data) != "hello" {
		t.Fatalf("Bytes mutation changed File: %q", string(f.Data))
	}
	sum := sha256.Sum256([]byte("hello"))
	if f.BlobSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("bad sha256 %s", f.BlobSHA256)
	}
	if f.RawSize != 5 {
		t.Fatalf("bad raw size %d", f.RawSize)
	}
}

func TestEmptyBlob(t *testing.T) {
	if EmptyBlob.BlobSHA256 != EmptyBlobSHA256 {
		t.Fatalf("bad empty sha %s", EmptyBlob.BlobSHA256)
	}
	if EmptyBlob.RawSize != 0 || len(EmptyBlob.Data) != 0 {
		t.Fatalf("bad empty blob")
	}
}

func TestSpliceInsertDeleteReplaceAndInverse(t *testing.T) {
	pre := New([]byte("abcdef"))
	r, err := Splice(pre, 1, 3, []byte("XYZ"))
	if err != nil {
		t.Fatal(err)
	}
	if string(r.Post.Data) != "aXYZef" {
		t.Fatalf("bad post %q", string(r.Post.Data))
	}
	if string(r.Deleted) != "bcd" {
		t.Fatalf("bad deleted %q", string(r.Deleted))
	}
	restored, err := r.ApplyInverse()
	if err != nil {
		t.Fatal(err)
	}
	if restored.BlobSHA256 != pre.BlobSHA256 || !bytes.Equal(restored.Data, pre.Data) || restored.RawSize != pre.RawSize {
		t.Fatalf("inverse did not restore bit-for-bit: %#v", restored)
	}
}

func TestSpliceCreateFromEmptyBlob(t *testing.T) {
	r, err := Splice(EmptyBlob, 0, 0, []byte("new"))
	if err != nil {
		t.Fatal(err)
	}
	if string(r.Post.Data) != "new" {
		t.Fatalf("bad post %q", string(r.Post.Data))
	}
	restored, err := r.ApplyInverse()
	if err != nil {
		t.Fatal(err)
	}
	if restored.BlobSHA256 != EmptyBlobSHA256 || len(restored.Data) != 0 {
		t.Fatalf("inverse from empty failed")
	}
}

func TestSpliceCopiesInsertedBytes(t *testing.T) {
	ins := []byte("Z")
	r, err := Splice(New([]byte("ab")), 1, 0, ins)
	if err != nil {
		t.Fatal(err)
	}
	ins[0] = 'Q'
	if string(r.Post.Data) != "aZb" {
		t.Fatalf("post changed after ins mutation: %q", string(r.Post.Data))
	}
	if string(r.InsBytes) != "Z" {
		t.Fatalf("ins bytes changed: %q", string(r.InsBytes))
	}
}

func TestReadLogicalLines(t *testing.T) {
	f := New([]byte("a\nb\r\nc\n"))
	all, err := f.Read(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if all != "a\nb\nc" {
		t.Fatalf("bad read %q", all)
	}
	one, err := f.Read(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if one != "b" {
		t.Fatalf("bad line %q", one)
	}
	if _, err := f.Read(4, 4); !errors.Is(err, ErrInvalidReadRange) {
		t.Fatalf("expected ErrInvalidReadRange got %v", err)
	}
}

func TestGrepRE2AndLimit(t *testing.T) {
	f := New([]byte("abc\nxyz\nabc\n"))
	got, err := f.Grep("a.c", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Line != 1 || got[1].Line != 3 {
		t.Fatalf("bad grep %#v", got)
	}
	limited, err := f.Grep("abc", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(limited) != 1 {
		t.Fatalf("limit ignored %#v", limited)
	}
	if _, err := f.Grep("(", 10); !errors.Is(err, ErrInvalidGrepPattern) {
		t.Fatalf("expected invalid pattern got %v", err)
	}
	if _, err := f.Grep(strings.Repeat("a", MaxGrepPatternBytes+1), 10); !errors.Is(err, ErrGrepPatternTooLarge) {
		t.Fatalf("expected pattern too large got %v", err)
	}
}

func TestDiffLineLCS(t *testing.T) {
	a := New([]byte("a\nb\nc\n"))
	b := New([]byte("a\nx\nc\n"))
	p := Diff(a, b)
	var ops []DiffOp
	for _, line := range p.Lines {
		ops = append(ops, line.Op)
	}
	want := []DiffOp{DiffEqual, DiffDel, DiffAdd, DiffEqual}
	if len(ops) != len(want) {
		t.Fatalf("bad ops %#v", ops)
	}
	for i := range want {
		if ops[i] != want[i] {
			t.Fatalf("bad ops %#v", ops)
		}
	}
}

func TestSpliceInvalid(t *testing.T) {
	pre := New([]byte("abc"))
	cases := []struct {
		off  int
		drop int
		ins  []byte
	}{
		{-1, 0, nil},
		{0, -1, nil},
		{4, 0, nil},
		{0, 4, nil},
		{2, 2, nil},
		{1, 3, nil},
	}
	for _, tc := range cases {
		_, err := Splice(pre, tc.off, tc.drop, tc.ins)
		if !errors.Is(err, ErrInvalidSplice) {
			t.Fatalf("expected ErrInvalidSplice off=%d drop=%d err=%v", tc.off, tc.drop, err)
		}
	}
}
