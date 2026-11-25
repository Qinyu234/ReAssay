package world

import "testing"

func TestSuspiciousButLegalPathsAreAccepted(t *testing.T) {
	__ractx := &_ra4de2023bCtx{v0: t}
	defer func() {
		value := recover()
		_ra4de2023bRecoverReturn(value)
	}()
	defer func() {
		_ra4de2023bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4de2023bCtx struct {
	v0     *testing.T
	v1     *World
	v2     []string
	v3     string
	v4     error
	v5     string
	v6     error
	v7     []string
	v8     error
	defers []func()
	t10    []string
}

func (__ractx *_ra4de2023bCtx) _ra4de2023bStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = []string{`notes~draft.txt`, `a~1b.txt`,
		`dir~/file.txt`, `my file.txt`, `space .txt`, `naïve-notes.txt`,
		`résumé~report.md`, `foo..bar`, `100%~done.txt`, `~leading-tilde`, `version~2-final`, `dir with space/f`}
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bRangeValue3() {
	__ractx.t10 = __ractx.v2
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bIfInit7() {
	__ractx.v4 = __ractx.v1.WriteBytes(__ractx.v3, []byte("ok:"+__ractx.v3))
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep9() {
	__ractx.v0.Errorf("WriteBytes(%q) = %v, want success", __ractx.v3, __ractx.v4)
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bThen8() {
	__ractx._ra4de2023bStep9()
	panic(_ra4de2023bLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bIf5() {
	__ractx._ra4de2023bIfInit7()
	if __ractx._ra4de2023bCond6() {
		__ractx._ra4de2023bThen8()
	}
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep10() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Read(__ractx.v3)
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bCond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep14() {
	__ractx.v0.Errorf("Read(%q) = %v, want success", __ractx.v3, __ractx.v6)
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bThen13() {
	__ractx._ra4de2023bStep14()
	panic(_ra4de2023bLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bIf11() {
	if __ractx._ra4de2023bCond12() {
		__ractx._ra4de2023bThen13()
	}
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bCond16() bool {
	return __ractx.v5 != "ok:"+__ractx.v3
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep18() {
	__ractx.v0.Errorf("Read(%q) = %q", __ractx.v3, __ractx.v5)
}
