package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectKey(t *testing.T) {
	cases := map[string]string{`C:\Users\Public\WorkPlace\ReAssay`: "--C-Users-Public-WorkPlace-ReAssay--",
		`/home/me/proj`: "--home-me-proj--", `/home/me/my proj`: "--home-me-my~0020proj--"}
	for cwd, want := range cases {
		if got := ProjectKey(cwd); got != want {
			t.Errorf("ProjectKey(%q) = %q, want %q", cwd, got, want)
		}
	}
}
func TestRoot(t *testing.T) {
	__ractx := &_ra492ec60dCtx{v0: t}
	defer func() {
		value := recover()
		_ra492ec60dRecoverReturn(value)
	}()
	defer func() {
		_ra492ec60dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra492ec60dCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     error
	v4     string
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_ra492ec60dCtx) _ra492ec60dStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2 = filepath.Join(__ractx.v1, "a", "b")
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIfInit4() {
	__ractx.v3 = os.MkdirAll(__ractx.v2, 0o755)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dThen5() {
	__ractx._ra492ec60dStep6()
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIf2() {
	__ractx._ra492ec60dIfInit4()
	if __ractx._ra492ec60dCond3() {
		__ractx._ra492ec60dThen5()
	}
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dCond8() bool {
	return __ractx.v4 != __ractx.v2
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIfInit9() {
	__ractx.v4 = Root(__ractx.v2)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dStep11() {
	__ractx.v0.Fatalf("should return the original directory when there is no .env, got %q", __ractx.v4)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dThen10() {
	__ractx._ra492ec60dStep11()
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIf7() {
	__ractx._ra492ec60dIfInit9()
	if __ractx._ra492ec60dCond8() {
		__ractx._ra492ec60dThen10()
	}
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dCond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dIfInit14() {
	__ractx.v5 = os.WriteFile(filepath.Join(__ractx.v1, ".env"), []byte("X=1\n"), 0o644)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dStep16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra492ec60dCtx) _ra492ec60dThen15() {
	__ractx._ra492ec60dStep16()
}
