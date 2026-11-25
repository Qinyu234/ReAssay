package world

import (
	"bytes"
	"reflect"
	"testing"
)

func TestMergeExternalPureDeletionBorrowsNeighborBytes(t *testing.T) {
	cases := []struct {
		name    string
		prior   string
		content string
	}{
		{"borrow left", "abcdef", "abdef"},
		{"borrow right", "xabc", "abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := tempWorld(t)
			if err := w.WriteBytes("p", []byte(tc.prior)); err != nil {
				t.Fatal(err)
			}
			before, err := w.Capture()
			if err != nil {
				t.Fatal(err)
			}
			if err := w.WriteBytes("p", []byte(tc.content)); err != nil {
				t.Fatal(err)
			}
			after, err := w.Capture()
			if err != nil {
				t.Fatal(err)
			}
			pairs, err := w.MergeExternal(before, after)
			if err != nil {
				t.Fatal(err)
			}
			if len(pairs) != 1 || pairs[0].Forward.Kind != KindSplice || len(pairs[0].Forward.Content) == 0 {
				t.Fatalf("pairs = %+v, want a splice with a non-empty inserted segment", pairs)
			}
			assertMergePairRoundTrip(t, w, pairs[0], []byte(tc.prior), []byte(tc.content))
		})
	}
}
