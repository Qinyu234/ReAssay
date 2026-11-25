package bash

import (
	"reflect"
	"testing"
)

func _rae150cf90All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae150cf90Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSingleQuotesAreLiteral(t *testing.T) {
	got := wordList(t, `echo 'a b $x \n "q"'`)
	want := []string{"echo", `a b $x \n "q"`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestDoubleQuotesOnlyEscapeQuoteAndBackslash(t *testing.T) {
	got := wordList(t, `echo "a \"b\" \\ $c \n"`)
	want := []string{"echo", `a "b" \ $c \n`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestBackslashEscapesOutsideQuotes(t *testing.T) {
	if got, want := wordList(t, `cp a\ b c`), []string{"cp", "a b", "c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := wordList(t, `echo \> f`), []string{"echo", ">", "f"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
func TestEmptyQuotesProduceAnEmptyWord(t *testing.T) {
	if got, want := wordList(t, `echo "" ''`), []string{"echo", "", ""}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := wordList(t, `a''b`), []string{"ab"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}
func withoutPos(tokens []Token) []Token {
	out := make([]Token, len(tokens))
	for index, token := range tokens {
		out[index] = Token{Kind: token.Kind, Text: token.Text}
	}
	return out
}
func TestUnquotedRedirectsAreTokens(t *testing.T) {
	__ractx := &_rac02a3d2fCtx{v0: t}
	defer func() {
		value := recover()
		_rac02a3d2fRecoverReturn(value)
	}()
	defer func() {
		_rac02a3d2fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac02a3d2fCtx struct {
	v0 *testing.T
	v1 []struct {
		line string
		want []Token
	}
	v2 struct {
		line string
		want []Token
	}
	v3     []Token
	v4     error
	defers []func()
	t6     []struct {
		line string
		want []Token
	}
}

func (__ractx *_rac02a3d2fCtx) _rac02a3d2fStep1() {
	__ractx.v1 = []struct {
		line string
		want []Token
	}{{"echo a > f", []Token{{Kind: Word, Text: "echo"}, {Kind: Word,
		Text: "a"}, {Kind: Redirect, Text: ""}, {Kind: Word,
		Text: "f"}}}, {"echo a >> f", []Token{{Kind: Word, Text: "echo"},
		{Kind: Word, Text: "a"}, {Kind: RedirectAppend, Text: ""},
		{Kind: Word, Text: "f"}}}, {"a>f", []Token{{Kind: Word,
		Text: "a"}, {Kind: Redirect, Text: ""}, {Kind: Word,
		Text: "f"}}}, {"a>>f", []Token{{Kind: Word, Text: "a"}, {Kind: RedirectAppend, Text: ""}, {Kind: Word, Text: "f"}}}}
}
func (__ractx *_rac02a3d2fCtx) _rac02a3d2fRangeValue3() {
	__ractx.t6 = __ractx.v1
}
