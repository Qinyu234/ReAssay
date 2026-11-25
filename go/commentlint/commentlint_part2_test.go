package commentlint

import "testing"

func TestScanCSSOnlyBlockComments(t *testing.T) {
	content := ".a { background: url(\"http://x//y\"); }\n" +
		"/* real */\n" + ".b { content: '/* not a comment */'; }\n" + "// not a comment\n"
	got := scanOne(t, "sample.css", content)
	want := []Finding{{Path: "sample.css", Line: 2, Column: 1, Text: "/* real */"}}
	assertFindings(t, got, want)
}
func TestScanHTMLOnlyMarkupComments(t *testing.T) {
	content := "<a href=\"http://x//y\">link // text</a>\n" + "<!-- real -->\n" + "<div>{/* text */}</div>\n"
	got := scanOne(t, "sample.html", content)
	want := []Finding{{Path: "sample.html", Line: 2, Column: 1, Text: "<!-- real -->"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellStringLiterals(t *testing.T) {
	content := "$a = 'x#y'\n" + "$b = \"x#y\"\n" + "$c = \"q`\"#y\"\n" +
		"$d = 'it''s # not'\n" + "$e = 1 # trailing\n" + "# standalone\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 5, Column: 8,
		Text: "# trailing"}, {Path: "sample.ps1", Line: 6, Column: 1, Text: "# standalone"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellHereStrings(t *testing.T) {
	content := "$a = @'\n" + "# not a comment\n" + "<# also not #>\n" +
		"'@\n" + "$b = @\"\n" + "# not either\n" + "\"@\n" + "# real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 8, Column: 1, Text: "# real"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellBlockComments(t *testing.T) {
	content := "$x = 1\n" + "$y = 2 <# inline\n" + "more #>\n" + "$z = 3 <# same line #> 4\n" + "$w = 4 # real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 2, Column: 8,
		Text: "<# inline more #>"}, {Path: "sample.ps1", Line: 4,
		Column: 8, Text: "<# same line #>"}, {Path: "sample.ps1", Line: 5, Column: 8, Text: "# real"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellShebangIsRejected(t *testing.T) {
	content := "#!/usr/bin/env pwsh\n" + "Write-Host 'ok'\n" + "# real\n"
	got := scanOne(t, "deploy.ps1", content)
	want := []Finding{{Path: "deploy.ps1", Line: 1, Column: 1,
		Text: "#!/usr/bin/env pwsh"}, {Path: "deploy.ps1", Line: 3, Column: 1, Text: "# real"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellUnclosedQuotesKeepScanning(t *testing.T) {
	content := "$a = 'oops\n" + "# real\n" + "$b = \"oops\n" + "# also real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 2, Column: 1,
		Text: "# real"}, {Path: "sample.ps1", Line: 4, Column: 1, Text: "# also real"}}
	assertFindings(t, got, want)
}
func TestScanPowerShellMultilineStrings(t *testing.T) {
	content := "$a = 'first\n" + "# not a comment\n" + "last'\n" +
		"$b = \"first\n" + "# not either\n" + "last\"\n" + "# real\n"
	got := scanOne(t, "sample.ps1", content)
	want := []Finding{{Path: "sample.ps1", Line: 7, Column: 1, Text: "# real"}}
	assertFindings(t, got, want)
}
