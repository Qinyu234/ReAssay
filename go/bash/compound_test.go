package bash

// 组合语法的解析测试：`!`、`( )`、`{ }`、嵌套与错误。
//
// 这里只检查「拆成了什么」；执行语义（cd 作用域、逆元）在 filesystem 的
// compound_test.go 里，因为记账与视角归 FS manager。

import (
	"strings"
	"testing"
)

func parseAtoms(t *testing.T, script string) []Atom {
	t.Helper()
	parsed, err := ParseScript(script)
	if err != nil {
		t.Fatalf("ParseScript(%q): %v", script, err)
	}
	return parsed.Atoms
}

// 子 shell 拆成「内部原子 + 一条只读结束标记」，共用同一个 scope。
func TestSubshellParsesIntoAtomsPlusMarker(t *testing.T) {
	atoms := parseAtoms(t, "( echo a; echo b )")
	if len(atoms) != 3 {
		t.Fatalf("atoms = %d, want 3", len(atoms))
	}
	if atoms[0].Op != OpStart || atoms[1].Op != OpSeq {
		t.Fatalf("ops = %v %v", atoms[0].Op, atoms[1].Op)
	}
	if len(atoms[0].enters) != 1 {
		t.Fatalf("first atom enters = %d", len(atoms[0].enters))
	}
	if atoms[2].leave == nil {
		t.Fatal("last atom is not the scope marker")
	}
	if atoms[2].leave != atoms[0].enters[0] {
		t.Fatal("marker and entry do not share the scope")
	}
	if atoms[0].scope != atoms[1].scope || atoms[0].scope == nil {
		t.Fatal("inner atoms do not share the scope")
	}
	if atoms[2].scope != nil {
		t.Fatal("the marker should report to the outer scope")
	}
	if atoms[2].Write() {
		t.Fatal("the marker must be read-only")
	}
	if atoms[2].Text != ")" {
		t.Fatalf("marker text = %q", atoms[2].Text)
	}
	if !atoms[0].enters[0].subshell {
		t.Fatal("( ) should be a subshell")
	}
	if got := atoms[0].Text; got != "echo a" {
		t.Fatalf("first atom text = %q", got)
	}
}

func TestBraceGroupParsesWithTrailingSemi(t *testing.T) {
	atoms := parseAtoms(t, "{ cd sub; cat x; }")
	if len(atoms) != 3 || atoms[2].leave == nil {
		t.Fatalf("atoms = %d", len(atoms))
	}
	if atoms[0].enters[0].subshell {
		t.Fatal("{ } must not be a subshell")
	}
	if atoms[2].Text != "}" {
		t.Fatalf("marker text = %q", atoms[2].Text)
	}
}

func TestBangParsesOnlyAtCommandHead(t *testing.T) {
	atoms := parseAtoms(t, "! cat missing.txt")
	if len(atoms) != 1 || !atoms[0].negate {
		t.Fatalf("negate = %v", atoms[0].negate)
	}
	if atoms[0].Text != "! cat missing.txt" {
		t.Fatalf("text = %q", atoms[0].Text)
	}

	// 词中间的 ! 是普通字符。
	atoms = parseAtoms(t, "echo hi!")
	if atoms[0].negate || atoms[0].Text != "echo hi!" {
		t.Fatalf("mid-word ! was treated as an operator: %+v", atoms[0])
	}

	// 复合命令前的 ! 挂在结束标记上：取反的是整组。
	atoms = parseAtoms(t, "! ( echo a )")
	if atoms[0].negate {
		t.Fatal("! before ( ) must not negate the first inner atom")
	}
	if !atoms[1].leave.negate {
		t.Fatal("! before ( ) must negate the group marker")
	}
}

func TestNestedGroupsParse(t *testing.T) {
	cases := []string{
		"( echo a; ( echo b; echo c ) )",
		"{ ( echo a ); }",
		"( ( echo a ) )",
		"( { cd d; echo x; } && cat y )",
		"! { cd d; echo x; }",
	}
	for _, script := range cases {
		atoms := parseAtoms(t, script)
		if len(atoms) == 0 {
			t.Errorf("%q parsed into no atoms", script)
		}
	}
}

func TestUnclosedGroupsAreRejected(t *testing.T) {
	cases := map[string]string{
		"( echo hi":              "unclosed (",
		"{ echo hi;":             "unclosed {",
		"( echo ( hi )":          "must start a command",
		"( echo hi && ( cat x )": "unclosed (",
		"{ cd sub; cat x;":       "unclosed {",
		"echo hi )":              ") without matching (",
		"echo hi; }":             "} without matching {",
		"{ echo hi }":            "brace group needs ';' before '}'",
		"( )":                    "paren group needs at least one command",
		"{ ; }":                  "; needs a command before it",
		"( echo hi && )":         "&& needs a command after it",
		"!":                      "! needs a command after it",
		"!! echo hi":             "!! is not supported",
		"! ! echo hi":            "!! is not supported",
		"( cat x ) | wc -l":      "group cannot be a pipe stage",
	}
	for script, want := range cases {
		_, err := ParseScript(script)
		if err == nil {
			t.Errorf("%q was accepted", script)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q error = %v, want %q", script, err, want)
		}
	}
}

func TestNestingDepthIsCapped(t *testing.T) {
	deep := func(levels int) string {
		return strings.Repeat("(", levels) + "echo x" + strings.Repeat(")", levels)
	}
	if _, err := ParseScript(deep(maxNesting)); err != nil {
		t.Fatalf("depth %d should parse: %v", maxNesting, err)
	}
	_, err := ParseScript(deep(maxNesting + 1))
	if err == nil || !strings.Contains(err.Error(), "nesting depth exceeds") {
		t.Fatalf("depth %d error = %v", maxNesting+1, err)
	}
}

func TestBackgroundIsStillDenied(t *testing.T) {
	for _, script := range []string{"a & b", "echo a&b", "echo a &"} {
		_, err := ParseScript(script)
		if err == nil || !strings.Contains(err.Error(), "background") {
			t.Errorf("%q error = %v", script, err)
		}
	}
}
