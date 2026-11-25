package commentlint

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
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
	content := "//go:build linux\n" + "//go:embed data.txt\n" +
		"\n" + "package main\n" + "\n" + "// plain comment\n" +
		"func main() {\n" + "\ts := \"http://example.test/a//b\"\n" + "\t_ = s\n" + "}\n"
	got := scanOne(t, "sample.go", content)
	want := []Finding{{Path: "sample.go", Line: 1, Column: 1,
		Text: "//go:build linux //go:embed data.txt"}, {Path: "sample.go", Line: 6, Column: 1, Text: "// plain comment"}}
	assertFindings(t, got, want)
}
func TestScanGoReportsBlockAndGenerateDirectives(t *testing.T) {
	content := "package main\n" + "\n" + "/* block\n" +
		"comment */\n" + "\n" + "//go:generate echo hi\n" + "func main() {}\n"
	got := scanOne(t, "sample.go", content)
	want := []Finding{{Path: "sample.go", Line: 3, Column: 1,
		Text: "/* block comment */"}, {Path: "sample.go", Line: 6, Column: 1, Text: "//go:generate echo hi"}}
	assertFindings(t, got, want)
}
func TestScanJavaScriptAndTypeScript(t *testing.T) {
	content := "const url = \"http://127.0.0.1:8000/v1\";\n" +
		"const quoted = '// not a comment';\n" +
		"const template = `// still not a comment`;\n" +
		"const escaped = \"a\\\"// not a comment\";\n" +
		"let x = 1; // line\n" + "let y = 2; /* block */\n" + "const re = /https?:\\/\\/[^ ]+/;\n"
	for _, ext := range []string{".js", ".ts"} {
		name := "sample" + ext
		got := scanOne(t, name, content)
		want := []Finding{{Path: name, Line: 5, Column: 12,
			Text: "// line"}, {Path: name, Line: 6, Column: 12, Text: "/* block */"}}
		assertFindings(t, got, want)
	}
}
func TestScanCLikeAndPython(t *testing.T) {
	cContent := "int main() {\n" + "\tconst char *s = \"http://x//y\";\n" +
		"\t// line comment\n" + "\t/* block comment */\n" + "\treturn 0;\n" + "}\n"
	for _, ext := range []string{".c", ".java", ".rs"} {
		name := "sample" + ext
		got := scanOne(t, name, cContent)
		want := []Finding{{Path: name, Line: 3, Column: 2,
			Text: "// line comment"}, {Path: name, Line: 4, Column: 2, Text: "/* block comment */"}}
		assertFindings(t, got, want)
	}
	pyContent := "\"\"\"# not a comment\"\"\"\n" + "s = \"a#b\"\n" + "x = 1 # real comment\n"
	got := scanOne(t, "sample.py", pyContent)
	want := []Finding{{Path: "sample.py", Line: 3, Column: 7, Text: "# real comment"}}
	assertFindings(t, got, want)
}
