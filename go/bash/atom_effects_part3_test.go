package bash

import (
	"reassay/world"
	"testing"
)

type _rad3fa8785Ctx struct {
	v0 *testing.T
	v1 []struct {
		script string
		want   []world.Op
	}
	v2 struct {
		script string
		want   []world.Op
	}
	v3     []Atom
	v4     []world.Op
	v5     int
	defers []func()
	t7     []struct {
		script string
		want   []world.Op
	}
	t8 []world.Op
}

func (__ractx *_rad3fa8785Ctx) _rad3fa8785Step1() {
	__ractx.v1 = []struct {
		script string
		want   []world.Op
	}{{"echo hi", nil}, {"touch a.txt", []world.Op{{Kind: world.KindRedirect,
		Path: "a.txt"}}}, {"cp a.txt b.txt", []world.Op{{Kind: world.KindCp,
		Src: "a.txt", Dst: "b.txt"}}}, {"mv a.txt b.txt",
		[]world.Op{{Kind: world.KindMv, Src: "a.txt", Dst: "b.txt"}}},
		{"rm a.txt", []world.Op{{Kind: world.KindRm, Path: "a.txt"}}},
		{"mkdir d", []world.Op{{Kind: world.KindMkdir, Path: "d"}}},
		{"rmdir d", []world.Op{{Kind: world.KindRmdir, Path: "d"}}},
		{"sed -i s/a/b/ a.txt", []world.Op{{Kind: world.KindSedSubst,
			Path: "a.txt"}}}, {"echo hi > f.txt", []world.Op{{Kind: world.KindRedirect,
			Path: "f.txt"}}}, {"echo hi >> f.txt",
			[]world.Op{{Kind: world.KindRedirectAppend, Path: "f.txt"}}},
		{"go build ./...", nil}, {"tsc --noEmit", nil}, {"git status",
			nil}, {"git log --oneline", nil}, {"git -C . status", nil},
		{"docker ps", nil}, {"kubectl get pods", nil}, {"git push",
			[]world.Op{{Kind: world.KindExtEffect, Path: "git push"}}},
		{"git commit -m x", []world.Op{{Kind: world.KindExtEffect,
			Path: "git commit -m x"}}}, {"git branch",
			[]world.Op{{Kind: world.KindExtEffect, Path: "git branch"}}},
		{"git tag v1", []world.Op{{Kind: world.KindExtEffect,
			Path: "git tag v1"}}}, {"git remote add origin x",
			[]world.Op{{Kind: world.KindExtEffect, Path: "git remote add origin x"}}},
		{"git config user.name x", []world.Op{{Kind: world.KindExtEffect,
			Path: "git config user.name x"}}}, {"docker config create cfg x",
			[]world.Op{{Kind: world.KindExtEffect, Path: "docker config create cfg x"}}},
		{"docker run alpine", []world.Op{{Kind: world.KindExtEffect,
			Path: "docker run alpine"}}}, {"curl https://example.com",
			[]world.Op{{Kind: world.KindExtEffect, Path: "curl https://example.com"}}}}
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785RangeValue3() {
	__ractx.t7 = __ractx.v1
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Step5() {
	__ractx.v3 = parseAtoms(__ractx.v0, __ractx.v2.script)
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Cond7() bool {
	return len(__ractx.v3) != 1
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Step9() {
	__ractx.v0.Fatalf("%q: got %d atoms", __ractx.v2.script, len(__ractx.v3))
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Then8() {
	__ractx._rad3fa8785Step9()
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785If6() {
	if __ractx._rad3fa8785Cond7() {
		__ractx._rad3fa8785Then8()
	}
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Step10() {
	__ractx.v4 = __ractx.v3[0].Effects()
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Cond12() bool {
	return len(__ractx.v4) != len(__ractx.v2.want)
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Step14() {
	__ractx.v0.Fatalf("%q: effects = %+v, want %+v", __ractx.v2.script, __ractx.v4, __ractx.v2.want)
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Then13() {
	__ractx._rad3fa8785Step14()
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785If11() {
	if __ractx._rad3fa8785Cond12() {
		__ractx._rad3fa8785Then13()
	}
}
