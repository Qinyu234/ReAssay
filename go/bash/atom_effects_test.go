package bash

import "testing"

func TestAtomWriteReadOnlyExternal(t *testing.T) {
	__ractx := &_ra48c277acCtx{v0: t}
	defer func() {
		value := recover()
		_ra48c277acRecoverReturn(value)
	}()
	defer func() {
		_ra48c277acRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra48c277acCtx struct {
	v0 *testing.T
	v1 []struct {
		script string
		writes bool
	}
	v2 struct {
		script string
		writes bool
	}
	v3     []Atom
	v4     bool
	defers []func()
	t6     []struct {
		script string
		writes bool
	}
}

func (__ractx *_ra48c277acCtx) _ra48c277acStep1() {
	__ractx.v1 = []struct {
		script string
		writes bool
	}{{"git status", false}, {"git log --oneline", false},
		{"docker ps", false}, {"kubectl get pods", false}, {"git push",
			true}, {"git commit -m x", true}, {"git branch", true},
		{"git tag v1", true}, {"git remote add origin x", true},
		{"git config user.name x", true}, {"docker config create cfg x",
			true}, {"docker run alpine", true}, {"go build ./...", true},
		{"tsc --noEmit", true}, {"curl https://example.com", true}, {"touch a.txt", true}}
}
func (__ractx *_ra48c277acCtx) _ra48c277acRangeValue3() {
	__ractx.t6 = __ractx.v1
}
func (__ractx *_ra48c277acCtx) _ra48c277acStep5() {
	__ractx.v3 = parseAtoms(__ractx.v0, __ractx.v2.script)
}
func (__ractx *_ra48c277acCtx) _ra48c277acCond7() bool {
	return len(__ractx.v3) != 1
}
func (__ractx *_ra48c277acCtx) _ra48c277acStep9() {
	__ractx.v0.Fatalf("%q: got %d atoms", __ractx.v2.script, len(__ractx.v3))
}
func (__ractx *_ra48c277acCtx) _ra48c277acThen8() {
	__ractx._ra48c277acStep9()
}
func (__ractx *_ra48c277acCtx) _ra48c277acIf6() {
	if __ractx._ra48c277acCond7() {
		__ractx._ra48c277acThen8()
	}
}
func (__ractx *_ra48c277acCtx) _ra48c277acCond11() bool {
	return __ractx.v4 != __ractx.v2.writes
}
func (__ractx *_ra48c277acCtx) _ra48c277acIfInit12() {
	__ractx.v4 = __ractx.v3[0].Write()
}
func (__ractx *_ra48c277acCtx) _ra48c277acStep14() {
	__ractx.v0.Fatalf("%q: Write() = %v, want %v", __ractx.v2.script, __ractx.v4, __ractx.v2.writes)
}
func (__ractx *_ra48c277acCtx) _ra48c277acThen13() {
	__ractx._ra48c277acStep14()
}
func (__ractx *_ra48c277acCtx) _ra48c277acIf10() {
	__ractx._ra48c277acIfInit12()
	if __ractx._ra48c277acCond11() {
		__ractx._ra48c277acThen13()
	}
}
