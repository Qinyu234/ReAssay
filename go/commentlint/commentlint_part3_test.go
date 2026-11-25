package commentlint

import "testing"

func TestScanPowerShellHashInBareWords(t *testing.T) {
	content := "Write-Host a#b\n" + "$u = http://x/#frag\n" +
		"Write-Host ${name#pattern}\n" + "Write-Host \"${name#pattern}\"\n" + "Write-Host a#b # real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 5, Column: 16, Text: "# real"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellCommentTokenBoundaries(t *testing.T) {
	content := "(Get-X)# after group\n" + "foo;# after semicolon\n" + "foo|# after pipe\n" + "if ($x) {# after brace\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 1, Column: 8,
		Text: "# after group"}, {Path: "sample.ps1", Line: 2, Column: 5,
		Text: "# after semicolon"}, {Path: "sample.ps1", Line: 3,
		Column: 5, Text: "# after pipe"}, {Path: "sample.ps1", Line: 4, Column: 10, Text: "# after brace"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellUnclosedHereString(t *testing.T) {
	content := "$a = @'\n" + "# inside\n" + "never closed\n"
	got := scanOne(t, "sample.ps1", content)
	if len(got) != 0 {
		t.Fatalf("unclosed here-string should not report a comment: %#v", got)
	}
}
func TestScanPowerShellUnclosedQuoteWithoutNewline(t *testing.T) {
	got := scanOne(t, "sample.ps1", "$a = \"oops")
	if len(got) != 0 {
		t.Fatalf("unclosed quote should not panic or report a comment: %#v", got)
	}
}
func TestScanHanCharactersAllowedOnlyInTopLevelREADMEZh(t *testing.T) {
	root := t.TempDir()
	chinese := string([]rune{0x4E2D, 0x6587})
	writeFile(t, root, "README_zh.md", "# Title\n"+chinese+"\n")
	writeFile(t, root, "docs/ARCH.md", "English only "+chinese+"\n")
	writeFile(t, root, "sub/README_zh.md", chinese+"\n")
	got, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	want := []Finding{{Path: "docs/ARCH.md", Line: 1, Column: 14,
		Text: "English only " + chinese}, {Path: "sub/README_zh.md", Line: 1, Column: 1, Text: chinese}}
	assertFindings(t, got, want)
}
func TestScanSkipsExcludedAndNonSourceComments(t *testing.T) {
	__ractx := &_ra250ca643Ctx{v0: t}
	defer func() {
		value := recover()
		_ra250ca643RecoverReturn(value)
	}()
	defer func() {
		_ra250ca643RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra250ca643Ctx struct {
	v0     *testing.T
	v1     string
	v2     []string
	v3     string
	v4     []Finding
	v5     error
	defers []func()
	t7     []string
}

func (__ractx *_ra250ca643Ctx) _ra250ca643Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Step2() {
	__ractx.v2 = []string{".git/a.js", ".tmp/a.js", ".tools/a.js",
		".scratch/a.js", ".reassay/a.js", "node_modules/a.js", "dist/a.js", "vendor/a.js", "archive/a.js"}
}
func (__ractx *_ra250ca643Ctx) _ra250ca643RangeValue4() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Step6() {
	writeFile(__ractx.v0, __ractx.v1, __ractx.v3, "// bad\n")
}
