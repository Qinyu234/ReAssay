package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInterruptMarker(t *testing.T) {
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}

	if _, ok, err := chain.Interrupted(); err != nil || ok {
		t.Fatalf("no marker expected at start: ok=%v err=%v", ok, err)
	}

	if err := chain.Begin("write a.txt"); err != nil {
		t.Fatal(err)
	}
	interrupt, ok, err := chain.Interrupted()
	if err != nil || !ok {
		t.Fatalf("marker written but unreadable: ok=%v err=%v", ok, err)
	}
	if interrupt.Cmd != "write a.txt" {
		t.Fatalf("wrong command recorded: %q", interrupt.Cmd)
	}
	if interrupt.At.IsZero() {
		t.Fatal("timestamp was not recorded")
	}

	if err := chain.End(); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := chain.Interrupted(); err != nil || ok {
		t.Fatalf("marker cleared but still present: ok=%v err=%v", ok, err)
	}
	if err := chain.End(); err != nil {
		t.Fatalf("clearing the marker twice returned an error: %v", err)
	}
}
