package commentlint

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func scanOne(t *testing.T, name, content string) []Finding {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, name, content)
	findings, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	return findings
}

func assertFindings(t *testing.T, got, want []Finding) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings mismatch\nactual: %#v\nwant: %#v", got, want)
	}
}

func TestScanGoRejectsAllCommentsIncludingDirectives(t *testing.T) {
	content := "//go:build linux\n" +
		"//go:embed data.txt\n" +
		"\n" +
		"package main\n" +
		"\n" +
		"// plain comment\n" +
		"func main() {\n" +
		"\ts := \"http://example.test/a//b\"\n" +
		"\t_ = s\n" +
		"}\n"
	got := scanOne(t, "sample.go", content)
	want := []Finding{
		{Path: "sample.go", Line: 1, Column: 1, Text: "//go:build linux //go:embed data.txt"},
		{Path: "sample.go", Line: 6, Column: 1, Text: "// plain comment"},
	}
	assertFindings(t, got, want)
}

func TestScanGoReportsBlockAndGenerateDirectives(t *testing.T) {
	content := "package main\n" +
		"\n" +
		"/* block\n" +
		"comment */\n" +
		"\n" +
		"//go:generate echo hi\n" +
		"func main() {}\n"
	got := scanOne(t, "sample.go", content)
	want := []Finding{
		{Path: "sample.go", Line: 3, Column: 1, Text: "/* block comment */"},
		{Path: "sample.go", Line: 6, Column: 1, Text: "//go:generate echo hi"},
	}
	assertFindings(t, got, want)
}

func TestScanJavaScriptAndTypeScript(t *testing.T) {
	content := "const url = \"http://127.0.0.1:8000/v1\";\n" +
		"const quoted = '// not a comment';\n" +
		"const template = `// still not a comment`;\n" +
		"const escaped = \"a\\\"// not a comment\";\n" +
		"let x = 1; // line\n" +
		"let y = 2; /* block */\n" +
		"const re = /https?:\\/\\/[^ ]+/;\n"
	for _, ext := range []string{".js", ".ts"} {
		name := "sample" + ext
		got := scanOne(t, name, content)
		want := []Finding{
			{Path: name, Line: 5, Column: 12, Text: "// line"},
			{Path: name, Line: 6, Column: 12, Text: "/* block */"},
		}
		assertFindings(t, got, want)
	}
}

func TestScanCLikeAndPython(t *testing.T) {
	cContent := "int main() {\n" +
		"\tconst char *s = \"http://x//y\";\n" +
		"\t// line comment\n" +
		"\t/* block comment */\n" +
		"\treturn 0;\n" +
		"}\n"
	for _, ext := range []string{".c", ".java", ".rs"} {
		name := "sample" + ext
		got := scanOne(t, name, cContent)
		want := []Finding{
			{Path: name, Line: 3, Column: 2, Text: "// line comment"},
			{Path: name, Line: 4, Column: 2, Text: "/* block comment */"},
		}
		assertFindings(t, got, want)
	}

	pyContent := "\"\"\"# not a comment\"\"\"\n" +
		"s = \"a#b\"\n" +
		"x = 1 # real comment\n"
	got := scanOne(t, "sample.py", pyContent)
	want := []Finding{
		{Path: "sample.py", Line: 3, Column: 7, Text: "# real comment"},
	}
	assertFindings(t, got, want)
}

func TestScanCSSOnlyBlockComments(t *testing.T) {
	content := ".a { background: url(\"http://x//y\"); }\n" +
		"/* real */\n" +
		".b { content: '/* not a comment */'; }\n" +
		"// not a comment\n"
	got := scanOne(t, "sample.css", content)
	want := []Finding{{Path: "sample.css", Line: 2, Column: 1, Text: "/* real */"}}
	assertFindings(t, got, want)
}

func TestScanHTMLOnlyMarkupComments(t *testing.T) {
	content := "<a href=\"http://x//y\">link // text</a>\n" +
		"<!-- real -->\n" +
		"<div>{/* text */}</div>\n"
	got := scanOne(t, "sample.html", content)
	want := []Finding{{Path: "sample.html", Line: 2, Column: 1, Text: "<!-- real -->"}}
	assertFindings(t, got, want)
}

func TestScanPowerShellStringLiterals(t *testing.T) {
	content := "$a = 'x#y'\n" +
		"$b = \"x#y\"\n" +
		"$c = \"q`\"#y\"\n" +
		"$d = 'it''s # not'\n" +
		"$e = 1 # trailing\n" +
		"# standalone\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{
		{Path: "sample.ps1", Line: 5, Column: 8, Text: "# trailing"},
		{Path: "sample.ps1", Line: 6, Column: 1, Text: "# standalone"},
	}
	assertFindings(t, got, want)
}

func TestScanPowerShellHereStrings(t *testing.T) {
	content := "$a = @'\n" +
		"# not a comment\n" +
		"<# also not #>\n" +
		"'@\n" +
		"$b = @\"\n" +
		"# not either\n" +
		"\"@\n" +
		"# real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 8, Column: 1, Text: "# real"}}
	assertFindings(t, got, want)
}

func TestScanPowerShellBlockComments(t *testing.T) {
	content := "$x = 1\n" +
		"$y = 2 <# inline\n" +
		"more #>\n" +
		"$z = 3 <# same line #> 4\n" +
		"$w = 4 # real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{
		{Path: "sample.ps1", Line: 2, Column: 8, Text: "<# inline more #>"},
		{Path: "sample.ps1", Line: 4, Column: 8, Text: "<# same line #>"},
		{Path: "sample.ps1", Line: 5, Column: 8, Text: "# real"},
	}
	assertFindings(t, got, want)
}

func TestScanPowerShellShebangIsRejected(t *testing.T) {
	content := "#!/usr/bin/env pwsh\n" +
		"Write-Host 'ok'\n" +
		"# real\n"
	got := scanOne(t, "deploy.ps1", content)
	want := []Finding{
		{Path: "deploy.ps1", Line: 1, Column: 1, Text: "#!/usr/bin/env pwsh"},
		{Path: "deploy.ps1", Line: 3, Column: 1, Text: "# real"},
	}
	assertFindings(t, got, want)
}

func TestScanPowerShellUnclosedQuotesKeepScanning(t *testing.T) {
	content := "$a = 'oops\n" +
		"# real\n" +
		"$b = \"oops\n" +
		"# also real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{
		{Path: "sample.ps1", Line: 2, Column: 1, Text: "# real"},
		{Path: "sample.ps1", Line: 4, Column: 1, Text: "# also real"},
	}
	assertFindings(t, got, want)
}

func TestScanPowerShellMultilineStrings(t *testing.T) {
	content := "$a = 'first\n" +
		"# not a comment\n" +
		"last'\n" +
		"$b = \"first\n" +
		"# not either\n" +
		"last\"\n" +
		"# real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 7, Column: 1, Text: "# real"}}
	assertFindings(t, got, want)
}

func TestScanPowerShellHashInBareWords(t *testing.T) {
	content := "Write-Host a#b\n" +
		"$u = http://x/#frag\n" +
		"Write-Host ${name#pattern}\n" +
		"Write-Host \"${name#pattern}\"\n" +
		"Write-Host a#b # real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 5, Column: 16, Text: "# real"}}
	assertFindings(t, got, want)
}

func TestScanPowerShellCommentTokenBoundaries(t *testing.T) {
	content := "(Get-X)# after group\n" +
		"foo;# after semicolon\n" +
		"foo|# after pipe\n" +
		"if ($x) {# after brace\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{
		{Path: "sample.ps1", Line: 1, Column: 8, Text: "# after group"},
		{Path: "sample.ps1", Line: 2, Column: 5, Text: "# after semicolon"},
		{Path: "sample.ps1", Line: 3, Column: 5, Text: "# after pipe"},
		{Path: "sample.ps1", Line: 4, Column: 10, Text: "# after brace"},
	}
	assertFindings(t, got, want)
}

func TestScanPowerShellUnclosedHereString(t *testing.T) {
	content := "$a = @'\n" +
		"# inside\n" +
		"never closed\n"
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
	want := []Finding{
		{Path: "docs/ARCH.md", Line: 1, Column: 14, Text: "English only " + chinese},
		{Path: "sub/README_zh.md", Line: 1, Column: 1, Text: chinese},
	}
	assertFindings(t, got, want)
}

func TestScanSkipsExcludedAndNonSourceComments(t *testing.T) {
	root := t.TempDir()
	excluded := []string{
		".git/a.js",
		".tmp/a.js",
		".tools/a.js",
		".scratch/a.js",
		".reassay/a.js",
		"node_modules/a.js",
		"dist/a.js",
		"vendor/a.js",
		"archive/a.js",
	}
	for _, name := range excluded {
		writeFile(t, root, name, "// bad\n")
	}
	writeFile(t, root, "notes.md", "<!-- markdown note -->\n")
	writeFile(t, root, "tool.ps1", "Write-Host 'ok'\n")
	writeFile(t, root, "data.json", "{\"url\":\"http://x//y\"}\n")
	writeFile(t, root, "ok.go", "package main\n")
	got, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("unexpected findings: %#v", got)
	}
}

func TestScanSortedAndDeterministic(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "b.js", "// b\n")
	writeFile(t, root, "a.js", "// a\n")
	writeFile(t, root, "sub/c.js", "// c\n")
	got, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	want := []Finding{
		{Path: "a.js", Line: 1, Column: 1, Text: "// a"},
		{Path: "b.js", Line: 1, Column: 1, Text: "// b"},
		{Path: "sub/c.js", Line: 1, Column: 1, Text: "// c"},
	}
	assertFindings(t, got, want)
}

func TestScanTrimsAndCapsText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "long.js", "// "+strings.Repeat("x", 300)+"\n")
	got, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want one finding: %#v", got)
	}
	if utf8.RuneCountInString(got[0].Text) != 160 {
		t.Fatalf("text length should be capped at 160 runes, got %d", utf8.RuneCountInString(got[0].Text))
	}
	if strings.Contains(got[0].Text, "\n") {
		t.Fatalf("text should not contain a newline: %q", got[0].Text)
	}
}

func TestScanMissingRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent")
	if _, err := Scan(root); err == nil {
		t.Fatal("missing root directory should return an error")
	}
}
