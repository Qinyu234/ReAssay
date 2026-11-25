package world

import "testing"

func TestSpliceNonUTF8Bytes(t *testing.T) {
	prior := []byte{0x00, 0xFF, 'a', 0xFE, 0x80, '\n'}
	op := Op{Kind: KindSplice, Path: "p", Off: 2, Drop: 2, Content: []byte{0x81, 0x00}}
	spliceRoundTrip(t, prior, op)
}
