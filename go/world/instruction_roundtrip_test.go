package world

import "testing"

func TestRedirectRoundTripExistingFile(t *testing.T) {
	roundTrip(t, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("new\n")},
		map[string]string{"a.txt": "old\n"})
}

func TestRedirectRoundTripNewFile(t *testing.T) {
	roundTrip(t, Op{Kind: KindRedirect, Path: "new.txt", Content: []byte("hi\n")}, nil)
}

func TestRedirectAppendRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindRedirectAppend, Path: "a.txt", Content: []byte("more\n")},
		map[string]string{"a.txt": "start\n"})
}

func TestSedSubstRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindSedSubst, Path: "a.txt", From: 2, To: 2, Content: []byte("X\n")},
		map[string]string{"a.txt": "a\nb\nc\n"})
}

func TestSedInsertRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindSedInsert, Path: "a.txt", After: 2, Content: []byte("N\n")},
		map[string]string{"a.txt": "a\nb\nc\n"})
}

func TestSedDeleteRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindSedDelete, Path: "a.txt", From: 2, To: 2},
		map[string]string{"a.txt": "a\nb\nc\n"})
}

func TestCpRoundTripExistingTarget(t *testing.T) {
	roundTrip(t, Op{Kind: KindCp, Src: "a.txt", Dst: "b.txt"},
		map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
}

func TestCpRoundTripNewTarget(t *testing.T) {
	roundTrip(t, Op{Kind: KindCp, Src: "a.txt", Dst: "b.txt"},
		map[string]string{"a.txt": "a\n"})
}

func TestMvRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindMv, Src: "a.txt", Dst: "b.txt"},
		map[string]string{"a.txt": "a\n"})
}

func TestMkdirRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindMkdir, Path: "d"}, nil)
}

func TestRmRoundTrip(t *testing.T) {
	roundTrip(t, Op{Kind: KindRm, Path: "a.txt"}, map[string]string{"a.txt": "a\n"})
}
