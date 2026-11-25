package world

import (
	"bytes"
	"testing"
)

func TestSplicePreservesBytes(t *testing.T) {
	cases := []struct {
		name    string
		prior   []byte
		off     uint64
		drop    uint64
		content []byte
		want    []byte
	}{
		{"crlf", []byte("a\r\nb\r\nc"), 3, 1, []byte("X"), []byte("a\r\nX\r\nc")},
		{"no trailing newline", []byte("abc"), 1, 1, []byte("X"), []byte("aXc")},
		{"empty file", nil, 0, 0, []byte("x"), []byte("x")},
		{"off zero", []byte("abc"), 0, 1, []byte("Z"), []byte("Zbc")},
		{"to end", []byte("abc"), 1, 2, []byte("Z"), []byte("aZ")},
		{"append at end", []byte("abc"), 3, 0, []byte("!"), []byte("abc!")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := tempWorld(t)
			if err := w.WriteBytes("p", tc.prior); err != nil {
				t.Fatal(err)
			}
			op := Op{Kind: KindSplice, Path: "p", Off: tc.off, Drop: tc.drop, Content: tc.content}
			inverse, err := op.Inverse(w)
			if err != nil {
				t.Fatalf("inverse: %v", err)
			}
			if err := op.Apply(w); err != nil {
				t.Fatalf("apply: %v", err)
			}
			got, err := w.ReadBytes("p")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("splice = %q, want %q", got, tc.want)
			}
			if err := inverse.Apply(w); err != nil {
				t.Fatalf("undo: %v", err)
			}
			got, err = w.ReadBytes("p")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tc.prior) {
				t.Fatalf("after undo = %q, want %q", got, tc.prior)
			}
		})
	}
}
