package reversibility

import (
	"reassay/world"
	"testing"
)

func TestMixedPlanUsesWorstCase(t *testing.T) {
	__ractx := &_ra53920988Ctx{v0: t}
	defer func() {
		value := recover()
		_ra53920988RecoverReturn(value)
	}()
	defer func() {
		_ra53920988RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra53920988Ctx struct {
	v0     *testing.T
	v1     Plan
	v2     Plan
	v3     int
	v4     string
	v5     Plan
	defers []func()
	t7     []string
}

func (__ractx *_ra53920988Ctx) _ra53920988Step1() {
	__ractx.v1 = Analyze([]world.Op{{Kind: world.KindRedirect,
		Path: "src/main.go"}, {Kind: world.KindRm, Path: "tmp/file"}})
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond3() bool {
	return __ractx.v1.Class != Conditional
}
func (__ractx *_ra53920988Ctx) _ra53920988Step5() {
	__ractx.v0.Fatalf("class of mixed reversible and conditionally reversible = %s, want conditional", __ractx.v1.Class)
}
func (__ractx *_ra53920988Ctx) _ra53920988Then4() {
	__ractx._ra53920988Step5()
}
func (__ractx *_ra53920988Ctx) _ra53920988If2() {
	if __ractx._ra53920988Cond3() {
		__ractx._ra53920988Then4()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond7() bool {
	return !__ractx.v1.NeedsCheckpoint
}
func (__ractx *_ra53920988Ctx) _ra53920988Step9() {
	__ractx.v0.Fatal("plans containing conditionally reversible operations must require a checkpoint")
}
func (__ractx *_ra53920988Ctx) _ra53920988Then8() {
	__ractx._ra53920988Step9()
}
func (__ractx *_ra53920988Ctx) _ra53920988If6() {
	if __ractx._ra53920988Cond7() {
		__ractx._ra53920988Then8()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond11() bool {
	return len(__ractx.v1.Residuals) != 1
}
func (__ractx *_ra53920988Ctx) _ra53920988Step13() {
	__ractx.v0.Fatalf("conditionally reversible residual count = %d, want 1", len(__ractx.v1.Residuals))
}
func (__ractx *_ra53920988Ctx) _ra53920988Then12() {
	__ractx._ra53920988Step13()
}
func (__ractx *_ra53920988Ctx) _ra53920988If10() {
	if __ractx._ra53920988Cond11() {
		__ractx._ra53920988Then12()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Step14() {
	__ractx.v2 = Analyze([]world.Op{{Kind: world.KindRedirect,
		Path: "src/main.go"}, {Kind: world.KindRm, Path: "tmp/file"},
		{Kind: world.KindExtEffect, Path: "git/main"}, {Kind: world.KindExtEffect, Path: "docker/image"}})
}
func (__ractx *_ra53920988Ctx) _ra53920988Cond16() bool {
	return __ractx.v2.Class != Irreversible
}
func (__ractx *_ra53920988Ctx) _ra53920988Step18() {
	__ractx.v0.Fatalf("class with external effects = %s, want irreversible", __ractx.v2.Class)
}
func (__ractx *_ra53920988Ctx) _ra53920988Then17() {
	__ractx._ra53920988Step18()
}
