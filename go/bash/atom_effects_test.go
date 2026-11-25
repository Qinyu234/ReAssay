package bash

import (
	"reflect"
	"testing"

	"reassay/world"
)

func TestAtomWriteReadOnlyExternal(t *testing.T) {
	cases := []struct {
		script string
		writes bool
	}{
		{"git status", false},
		{"git log --oneline", false},
		{"docker ps", false},
		{"kubectl get pods", false},
		{"git push", true},
		{"git commit -m x", true},
		{"git branch", true},
		{"git tag v1", true},
		{"git remote add origin x", true},
		{"git config user.name x", true},
		{"docker config create cfg x", true},
		{"docker run alpine", true},
		{"go build ./...", true},
		{"tsc --noEmit", true},
		{"curl https://example.com", true},
		{"touch a.txt", true},
	}
	for _, tc := range cases {
		atoms := parseAtoms(t, tc.script)
		if len(atoms) != 1 {
			t.Fatalf("%q: got %d atoms", tc.script, len(atoms))
		}
		if got := atoms[0].Write(); got != tc.writes {
			t.Fatalf("%q: Write() = %v, want %v", tc.script, got, tc.writes)
		}
	}
}

func TestAtomEffects(t *testing.T) {
	cases := []struct {
		script string
		want   []world.Op
	}{
		{"echo hi", nil},
		{"touch a.txt", []world.Op{{Kind: world.KindRedirect, Path: "a.txt"}}},
		{"cp a.txt b.txt", []world.Op{{Kind: world.KindCp, Src: "a.txt", Dst: "b.txt"}}},
		{"mv a.txt b.txt", []world.Op{{Kind: world.KindMv, Src: "a.txt", Dst: "b.txt"}}},
		{"rm a.txt", []world.Op{{Kind: world.KindRm, Path: "a.txt"}}},
		{"mkdir d", []world.Op{{Kind: world.KindMkdir, Path: "d"}}},
		{"rmdir d", []world.Op{{Kind: world.KindRmdir, Path: "d"}}},
		{"sed -i s/a/b/ a.txt", []world.Op{{Kind: world.KindSedSubst, Path: "a.txt"}}},
		{"echo hi > f.txt", []world.Op{{Kind: world.KindRedirect, Path: "f.txt"}}},
		{"echo hi >> f.txt", []world.Op{{Kind: world.KindRedirectAppend, Path: "f.txt"}}},
		{"go build ./...", nil},
		{"tsc --noEmit", nil},
		{"git status", nil},
		{"git log --oneline", nil},
		{"git -C . status", nil},
		{"docker ps", nil},
		{"kubectl get pods", nil},
		{"git push", []world.Op{{Kind: world.KindExtEffect, Path: "git push"}}},
		{"git commit -m x", []world.Op{{Kind: world.KindExtEffect, Path: "git commit -m x"}}},
		{"git branch", []world.Op{{Kind: world.KindExtEffect, Path: "git branch"}}},
		{"git tag v1", []world.Op{{Kind: world.KindExtEffect, Path: "git tag v1"}}},
		{"git remote add origin x", []world.Op{{Kind: world.KindExtEffect, Path: "git remote add origin x"}}},
		{"git config user.name x", []world.Op{{Kind: world.KindExtEffect, Path: "git config user.name x"}}},
		{"docker config create cfg x", []world.Op{{Kind: world.KindExtEffect, Path: "docker config create cfg x"}}},
		{"docker run alpine", []world.Op{{Kind: world.KindExtEffect, Path: "docker run alpine"}}},
		{"curl https://example.com", []world.Op{{Kind: world.KindExtEffect, Path: "curl https://example.com"}}},
	}
	for _, tc := range cases {
		atoms := parseAtoms(t, tc.script)
		if len(atoms) != 1 {
			t.Fatalf("%q: got %d atoms", tc.script, len(atoms))
		}
		got := atoms[0].Effects()
		if len(got) != len(tc.want) {
			t.Fatalf("%q: effects = %+v, want %+v", tc.script, got, tc.want)
		}
		for index := range got {
			if !reflect.DeepEqual(got[index], tc.want[index]) {
				t.Fatalf("%q: effects[%d] = %+v, want %+v", tc.script, index, got[index], tc.want[index])
			}
		}
	}
}
