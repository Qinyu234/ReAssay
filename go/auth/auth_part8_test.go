package auth

import (
	"go/token"
	"testing"
)

func TestA4CannotWiden(t *testing.T) {
	parent := Rights{read: []string{"src/**"}, write: []string{"out/**"},
		exec: []string{"git"}, net: false, maxBytes: 100, maxAtoms: 10}
	assertWidening := func(t *testing.T, child Rights, wantInError string) {
		(&reassayLit36cf8c60Capture{v0: parent}).reassayLit36cf8c60(t, child, wantInError)
	}

	t.Run("one extra Read", func(t *testing.T) {
		child := parent
		child.read = append(append([]string{}, parent.read...), "etc/**")
		assertWidening(t, child, "read path pattern")
	})
	t.Run("one extra Write", func(t *testing.T) {
		child := parent
		child.write = append(append([]string{}, parent.write...), "etc/**")
		assertWidening(t, child, "write path pattern")
	})
	t.Run("one extra Exec", func(t *testing.T) {
		child := parent
		child.exec = append(append([]string{}, parent.exec...), "rm")
		assertWidening(t, child, "executable list")
	})
	t.Run("Net from false to true", func(t *testing.T) {
		child := parent
		child.net = true
		assertWidening(t, child, "network egress")
	})
	t.Run("MaxBytes grows", func(t *testing.T) {
		child := parent
		child.maxBytes = parent.maxBytes + 1
		assertWidening(t, child, "write budget")
	})
	t.Run("MaxAtoms grows", func(t *testing.T) {
		child := parent
		child.maxAtoms = parent.maxAtoms + 1
		assertWidening(t, child, "atom limit")
	})
	t.Run("MaxBytes from finite to unlimited", func(t *testing.T) {
		child := parent
		child.maxBytes = unlimitedBudget
		assertWidening(t, child, "unlimited")
	})
	t.Run("MaxAtoms from finite to unlimited", func(t *testing.T) {
		child := parent
		child.maxAtoms = unlimitedBudget
		assertWidening(t, child, "unlimited")
	})
}
func TestA5ZeroValueDeniesEverything(t *testing.T) {
	var zero Rights
	assertDenied(t, zero.AllowsRead("a.txt"), "zero value reading a.txt")
	assertDenied(t, zero.AllowsWrite("a.txt"), "zero value writing a.txt")
	assertDenied(t, zero.AllowsExec("git"), "zero value executing git")
	partial := []Rights{{net: true}, {maxBytes: 100, maxAtoms: 100},
		{net: true, maxBytes: 100, maxAtoms: 100}, {maxBytes: -1, maxAtoms: -1}}
	for i, r := range partial {
		assertDenied(t, r.AllowsRead("a"), "partial[%d] read", i)
		assertDenied(t, r.AllowsWrite("a"), "partial[%d] write", i)
		assertDenied(t, r.AllowsExec("git"), "partial[%d] exec", i)
	}
}

type apiSurface struct {
	t             *testing.T
	found         map[string]bool
	rightsFields  map[string]bool
	optionsFields map[string]bool
	fset          *token.FileSet
}

func TestA5ExportedSurfaceMinimal(t *testing.T) {
	surface := collectAPISurface(t)
	checkExportedNames(t, surface.found)
	checkRightsFields(t, surface.rightsFields)
	checkOptionsFields(t, surface.optionsFields)
	checkRightsReflection(t)
}
