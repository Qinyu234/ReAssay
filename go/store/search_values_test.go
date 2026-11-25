package store

import (
	"strings"
	"testing"
)

func TestSearchTextDecodesEscapedValues(t *testing.T) {
	raw := []byte(`{"content":"CAF\u00c9 <tag> \\ path\nnext \ud83d\ude42",` + `"nested":{"value":"deep needle"}}`)
	text := searchText(raw)
	for _, want := range []string{"café", "<tag>", `\ path`, "next", "🙂", "deep needle"} {
		if !strings.Contains(text, want) {
			t.Fatalf("decoded search text does not contain %q: %q", want, text)
		}
	}
}
func TestSearchTextOmitsObjectKeysAndJSONEscapes(t *testing.T) {
	__ractx := &_ra1bf34f97Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1bf34f97RecoverReturn(value)
	}()
	defer func() {
		_ra1bf34f97RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1bf34f97Ctx struct {
	v0     *testing.T
	v1     []byte
	v2     string
	v3     string
	defers []func()
	t5     []string
}

func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Step1() {
	__ractx.v1 = []byte(`{"key_needle":"plain","nested":{"escape_needle":"ordinary"},"value":"\u003c"}`)
	__ractx.v2 = searchText(__ractx.v1)
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97RangeValue3() {
	__ractx.t5 = []string{"key_needle", "escape_needle", `\u003c`, `"value"`, `{"`}
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Cond6() bool {
	return strings.Contains(__ractx.v2, __ractx.v3)
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Step8() {
	__ractx.v0.Fatalf("search text contains JSON key or escape %q: %q", __ractx.v3, __ractx.v2)
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Then7() {
	__ractx._ra1bf34f97Step8()
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97If5() {
	if __ractx._ra1bf34f97Cond6() {
		__ractx._ra1bf34f97Then7()
	}
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Loop4() {
	__ractx._ra1bf34f97If5()
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Range2() {
	__ractx._ra1bf34f97RangeValue3()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra1bf34f97RunLoop(1, func() {
			__ractx._ra1bf34f97Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Cond10() bool {
	return !strings.Contains(__ractx.v2, "<")
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Step12() {
	__ractx.v0.Fatalf("decoded angle bracket is missing: %q", __ractx.v2)
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97Then11() {
	__ractx._ra1bf34f97Step12()
}
func (__ractx *_ra1bf34f97Ctx) _ra1bf34f97If9() {
	if __ractx._ra1bf34f97Cond10() {
		__ractx._ra1bf34f97Then11()
	}
}
func (__ractx *_ra1bf34f97Ctx) execute() {
	__ractx._ra1bf34f97Step1()
	__ractx._ra1bf34f97Range2()
	__ractx._ra1bf34f97If9()
}

var _ra1bf34f97Return = &struct{}{}

type _ra1bf34f97Loop struct {
	id        int
	breakLoop bool
}
