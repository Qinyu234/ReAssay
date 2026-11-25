package world

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestRenameChangesOnlyCase(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("a.txt", "A.TXT"); err != nil {
		t.Fatalf("case-only rename: %v", err)
	}
	if got, err := w.Read("A.TXT"); err != nil || got != "hello" {
		t.Fatalf("Read(A.TXT) = %q, %v", got, err)
	}
	entries, err := os.ReadDir(w.Root())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	if !reflect.DeepEqual(names, []string{"A.TXT"}) {
		t.Fatalf("root entries = %v, want [A.TXT]", names)
	}
}
