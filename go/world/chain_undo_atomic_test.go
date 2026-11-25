package world

import (
	"sync"
	"testing"
)

func TestUndoGroupNeverUndoesANewerGroup(t *testing.T) {
	for round := 0; round < 20; round++ {
		w := tempWorld(t)
		chain, err := OpenChain(w.State())
		if err != nil {
			t.Fatal(err)
		}
		appendWrite(t, w, chain, "a.txt", "a", "gA")
		appendWrite(t, w, chain, "b.txt", "b", "gB")

		newer := Pair{
			Forward: Op{Kind: KindRedirect, Path: "c.txt", Content: []byte("c")},
			Inverse: Op{Kind: KindUnlink, Path: "c.txt"},
		}
		start := make(chan struct{})
		var wait sync.WaitGroup
		wait.Add(2)
		var count int
		var undoErr error
		go func() {
			defer wait.Done()
			<-start
			count, undoErr = chain.UndoGroup(w, "gA")
		}()
		go func() {
			defer wait.Done()
			<-start
			_, _ = chain.AppendAtom("newer", "", "gC", 1, []Pair{newer})
		}()
		close(start)
		wait.Wait()

		if undoErr != nil {
			continue
		}
		if count != 1 {
			t.Fatalf("round %d undid %d records, want 1", round, count)
		}
		records, err := chain.Records()
		if err != nil {
			t.Fatal(err)
		}
		for index := len(records) - 1; index >= 0; index-- {
			if records[index].Kind != KindUndo {
				continue
			}
			if len(records[index].Pairs) != 1 || records[index].Pairs[0].Forward.Path != "a.txt" {
				t.Fatalf("round %d undid the wrong record: %+v", round, records[index])
			}
			break
		}
	}
}
