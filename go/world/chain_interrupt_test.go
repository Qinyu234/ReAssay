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
		t.Fatalf("一开始不该有记号：ok=%v err=%v", ok, err)
	}

	if err := chain.Begin("write a.txt"); err != nil {
		t.Fatal(err)
	}
	interrupt, ok, err := chain.Interrupted()
	if err != nil || !ok {
		t.Fatalf("留了记号却读不到：ok=%v err=%v", ok, err)
	}
	if interrupt.Cmd != "write a.txt" {
		t.Fatalf("命令记错了：%q", interrupt.Cmd)
	}
	if interrupt.At.IsZero() {
		t.Fatal("时刻没记")
	}

	if err := chain.End(); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := chain.Interrupted(); err != nil || ok {
		t.Fatalf("撤了记号却还在：ok=%v err=%v", ok, err)
	}
	if err := chain.End(); err != nil {
		t.Fatalf("重复撤记号报错了：%v", err)
	}
}

func TestInterruptMarkerCorrupt(t *testing.T) {
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(chain.Path()), "pending.json")
	if err := os.WriteFile(path, []byte("{坏"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := chain.Interrupted(); err == nil || ok {
		t.Fatalf("坏掉的记号应当报错：ok=%v err=%v", ok, err)
	}
}
