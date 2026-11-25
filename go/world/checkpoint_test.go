package world

import (
	"crypto/sha256"
	"errors"
	"testing"
)

func TestCheckpointAcceptsValidPairs(t *testing.T) {
	sum := sha256.Sum256([]byte("x"))
	pairs := []Pair{
		{Forward: Op{Kind: KindRm, Path: "a.txt"}, Inverse: Op{Kind: KindRmUndo, Path: "a.txt", Pre: sum[:]}},
		{Forward: Op{Kind: KindMv, Src: "a", Dst: "b"}, Inverse: Op{Kind: KindMv, Src: "b", Dst: "a"}},
		{Forward: Op{Kind: KindCp, Src: "a", Dst: "b"}, Inverse: Op{Kind: KindRedirect, Path: "b"}},
		{Forward: Op{Kind: KindMkdir, Path: "d"}, Inverse: Op{Kind: KindRmdir, Path: "d"}},
		{Forward: Op{Kind: KindSedSubst, Path: "s"}, Inverse: Op{Kind: KindSedRestore, Path: "s"}},
		{Forward: Op{Kind: KindExtEffect, Path: "git push"}, Inverse: Op{Kind: KindExtEffectUndo, Path: "git push"}},
	}
	if err := Checkpoint(pairs); err != nil {
		t.Fatalf("Checkpoint: %v", err)
	}
}

func TestCheckpointRejectsMissingDigest(t *testing.T) {
	pair := Pair{
		Forward: Op{Kind: KindRm, Path: "a.txt"},
		Inverse: Op{Kind: KindRmUndo, Path: "a.txt"},
	}
	err := Checkpoint([]Pair{pair})
	if !errors.Is(err, ErrUnrecoverablePair) {
		t.Fatalf("Checkpoint error = %v, want ErrUnrecoverablePair", err)
	}
}

func TestCheckpointRejectsWrongInverse(t *testing.T) {
	pair := Pair{
		Forward: Op{Kind: KindRm, Path: "a.txt"},
		Inverse: Op{Kind: KindRedirect, Path: "a.txt"},
	}
	err := Checkpoint([]Pair{pair})
	if !errors.Is(err, ErrUnrecoverablePair) {
		t.Fatalf("Checkpoint error = %v, want ErrUnrecoverablePair", err)
	}
}

func TestCheckpointRejectsUnswappedMove(t *testing.T) {
	pair := Pair{
		Forward: Op{Kind: KindMv, Src: "a", Dst: "b"},
		Inverse: Op{Kind: KindMv, Src: "a", Dst: "b"},
	}
	err := Checkpoint([]Pair{pair})
	if !errors.Is(err, ErrUnrecoverablePair) {
		t.Fatalf("Checkpoint error = %v, want ErrUnrecoverablePair", err)
	}
}
