package world_test

import (
	"testing"

	"reassay/world"
)

func FuzzSpliceOp(f *testing.F) {
	const maxTotal = 64 << 10

	w, err := world.Open(f.TempDir())
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	const path = "fuzz/splice.bin"

	f.Add([]byte("hello world"), []byte("hello brave world"))
	f.Add([]byte{}, []byte("brand new file"))
	f.Add([]byte("delete me"), []byte{})
	f.Add([]byte{0x00, 0x01, 0x02, 0x03}, []byte{0xff, 0x00, 0x02, 0x03, 0x04})

	f.Fuzz(func(t *testing.T, prior, content []byte) {
		(&reassayLita6a2aafdCapture{v0: maxTotal, v1: w, v2: path}).reassayLita6a2aafd(t, prior, content)
	},
	)
}
