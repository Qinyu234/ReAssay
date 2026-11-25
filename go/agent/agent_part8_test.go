package agent

import (
	"os"
	"strings"
	"testing"
)

func TestFormatForModelShowsExitCode(t *testing.T) {
	got := formatForModel(Result{Output: "boom", ExitCode: 2})
	if !strings.Contains(got, "boom") || !strings.Contains(got, "exit code 2") {
		t.Fatalf("unexpected format: %q", got)
	}
}
func TestFormatForModelTruncationHidesHostPath(t *testing.T) {
	__ractx := &_ra13faef42Ctx{v0: t}
	defer func() {
		value := recover()
		_ra13faef42RecoverReturn(value)
	}()
	defer func() {
		_ra13faef42RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra13faef42Ctx struct {
	v0     *testing.T
	v1     string
	v2     Result
	v3     string
	v4     string
	v5     string
	defers []func()
	t7     []string
	t8     []string
}

func (__ractx *_ra13faef42Ctx) _ra13faef42Step1() {
	__ractx.v1 = strings.Repeat("one line of output\n", maxLines+10)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Step2() {
	__ractx.v2 = truncate(__ractx.v1)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Cond4() bool {
	return !__ractx.v2.Truncated || __ractx.v2.FullPath == ""
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Step6() {
	__ractx.v0.Fatalf("should truncate and preserve full text: %+v", __ractx.v2)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Then5() {
	__ractx._ra13faef42Step6()
}
func (__ractx *_ra13faef42Ctx) _ra13faef42If3() {
	if __ractx._ra13faef42Cond4() {
		__ractx._ra13faef42Then5()
	}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Step7() {
	__ractx.v0.Cleanup(func() {
		os.Remove(__ractx.v2.FullPath)
	})
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Step8() {
	__ractx.v3 = formatForModel(__ractx.v2)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Cond10() bool {
	return strings.Contains(__ractx.v3, __ractx.v2.FullPath)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Step12() {
	__ractx.v0.Fatalf("note contains FullPath: %q", __ractx.v3)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Then11() {
	__ractx._ra13faef42Step12()
}
func (__ractx *_ra13faef42Ctx) _ra13faef42If9() {
	if __ractx._ra13faef42Cond10() {
		__ractx._ra13faef42Then11()
	}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42RangeValue14() {
	__ractx.t7 = strings.FieldsFunc(os.TempDir(), func(r rune) bool {
		return r == '\\' || r == '/'
	})
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Cond17() bool {
	return len(__ractx.v4) < 4
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Then18() {
	panic(_ra13faef42Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra13faef42Ctx) _ra13faef42If16() {
	if __ractx._ra13faef42Cond17() {
		__ractx._ra13faef42Then18()
	}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Cond20() bool {
	return strings.Contains(__ractx.v3, __ractx.v4)
}
