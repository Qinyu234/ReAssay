package bash

import (
	"reflect"
	"testing"
)

func wordList(t *testing.T, line string) []string {
	t.Helper()
	tokens, err := Split(line)
	if err != nil {
		t.Fatalf("Split(%q): %v", line, err)
	}
	out := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		if tok.Kind != Word {
			t.Fatalf("Split(%q): expected word, got kind %d", line, tok.Kind)
		}
		out = append(out, tok.Text)
	}
	return out
}

func TestEmptyLineAndCollapsedSeparators(t *testing.T) {
	if tokens, err := Split(""); err != nil || len(tokens) != 0 {
		t.Fatalf("empty line: %v %v", tokens, err)
	}
	if tokens, err := Split(" \t  "); err != nil || len(tokens) != 0 {
		t.Fatalf("blank line: %v %v", tokens, err)
	}
	if got, want := wordList(t, "  a\t b   c "), []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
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

// bare 去掉位置字段：切词的主要契约是 Kind + Text，偏移只给 fd 判定用。
func withoutPos(tokens []Token) []Token {
	out := make([]Token, len(tokens))
	for index, token := range tokens {
		out[index] = Token{Kind: token.Kind, Text: token.Text}
	}
	return out
}

func TestUnquotedRedirectsAreTokens(t *testing.T) {
	cases := []struct {
		line string
		want []Token
	}{
		{"echo a > f", []Token{{Kind: Word, Text: "echo"}, {Kind: Word, Text: "a"}, {Kind: Redirect, Text: ""}, {Kind: Word, Text: "f"}}},
		{"echo a >> f", []Token{{Kind: Word, Text: "echo"}, {Kind: Word, Text: "a"}, {Kind: RedirectAppend, Text: ""}, {Kind: Word, Text: "f"}}},
		{"a>f", []Token{{Kind: Word, Text: "a"}, {Kind: Redirect, Text: ""}, {Kind: Word, Text: "f"}}},
		{"a>>f", []Token{{Kind: Word, Text: "a"}, {Kind: RedirectAppend, Text: ""}, {Kind: Word, Text: "f"}}},
	}
	for _, c := range cases {
		got, err := Split(c.line)
		if err != nil {
			t.Fatalf("Split(%q): %v", c.line, err)
		}
		if !reflect.DeepEqual(withoutPos(got), withoutPos(c.want)) {
			t.Fatalf("Split(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}

func TestQuotedRedirectsStayLiteralText(t *testing.T) {
	if got, want := wordList(t, `echo "a > b"`), []string{"echo", "a > b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := wordList(t, `echo 'x >> y'`), []string{"echo", "x >> y"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestUnquotedPipesAreTokens(t *testing.T) {
	got, err := Split("echo a | wc -l")
	if err != nil {
		t.Fatal(err)
	}
	want := []Token{{Kind: Word, Text: "echo"}, {Kind: Word, Text: "a"}, {Kind: Pipe, Text: ""}, {Kind: Word, Text: "wc"}, {Kind: Word, Text: "-l"}}
	if !reflect.DeepEqual(withoutPos(got), withoutPos(want)) {
		t.Fatalf("got %v want %v", got, want)
	}
	if got, want := wordList(t, `echo "a | b"`), []string{"echo", "a | b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestFreeShellOutsideQuotesIsRejected(t *testing.T) {
	for _, line := range []string{"echo $(x)", "echo `x`", "a & b", "echo a&b", "echo a &"} {
		if _, err := Split(line); err == nil {
			t.Errorf("accepted free shell: %q", line)
		}
	}
	for _, line := range []string{`echo "a & b"`, `echo 'a & b'`} {
		if _, err := Split(line); err != nil {
			t.Errorf("rejected literal: %q: %v", line, err)
		}
	}
}

func TestOperatorsAreTokens(t *testing.T) {
	cases := map[string][]Token{
		"a && b": {{Kind: Word, Text: "a"}, {Kind: And, Text: ""}, {Kind: Word, Text: "b"}},
		"a || b": {{Kind: Word, Text: "a"}, {Kind: Or, Text: ""}, {Kind: Word, Text: "b"}},
		"a; b":   {{Kind: Word, Text: "a"}, {Kind: Semi, Text: ""}, {Kind: Word, Text: "b"}},
	}
	for line, want := range cases {
		got, err := Split(line)
		if err != nil {
			t.Fatalf("Split(%q): %v", line, err)
		}
		if !reflect.DeepEqual(withoutPos(got), want) {
			t.Errorf("Split(%q) = %v, want %v", line, got, want)
		}
	}
}

func TestDollarIsSpecialOnlyBeforeAnExpansion(t *testing.T) {
	for _, line := range []string{"echo $HOME", "echo ${x}", "echo $((1+2))", "echo $?", "echo $1", "echo $_x"} {
		if _, err := Split(line); err == nil {
			t.Errorf("accepted expansion: %q", line)
		}
	}
	if got, want := wordList(t, `echo s/$/x/`), []string{"echo", "s/$/x/"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := wordList(t, "echo a$ b"), []string{"echo", "a$", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	if got, want := wordList(t, "echo 100$"), []string{"echo", "100$"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestUnbalancedAndTrailingBackslashAreRejected(t *testing.T) {
	cases := map[string]string{
		`echo "abc`:  "unbalanced double quote",
		`echo 'abc`:  "unbalanced single quote",
		`cp a\`:      "trailing backslash",
		`echo "abc\`: "trailing backslash",
	}
	for line, want := range cases {
		_, err := Split(line)
		if err == nil {
			t.Errorf("accepted malformed line: %q", line)
			continue
		}
		if err.Error() != want {
			t.Errorf("Split(%q) error = %q, want %q", line, err, want)
		}
	}
}
