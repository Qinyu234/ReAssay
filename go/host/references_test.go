package host

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestReferencesMarkdownAndReverse(t *testing.T) {
	files := map[string][]byte{
		"README.md":      []byte("# Demo\n\n- [src/main.go](src/main.go)\n- notes/todo.md\n"),
		"src/main.go":    []byte("package main\n"),
		"notes/todo.md":  []byte("# TODO\n"),
		"notes/other.md": []byte("# Other\n"),
	}
	got := buildReferences(files, "README.md", 7, standardReferenceLimits)
	if got.Path != "README.md" || got.Line != 7 || got.Truncated {
		t.Fatalf("response = %+v", got)
	}
	if len(got.Outgoing) != 2 {
		t.Fatalf("outgoing = %+v，想要 2 条", got.Outgoing)
	}
	if got.Outgoing[0].Path != "notes/todo.md" || got.Outgoing[0].Line != 4 || got.Outgoing[0].Kind != "path" {
		t.Errorf("outgoing[0] = %+v", got.Outgoing[0])
	}
	if got.Outgoing[1].Path != "src/main.go" || got.Outgoing[1].Line != 3 || got.Outgoing[1].Kind != "link" {
		t.Errorf("outgoing[1] = %+v", got.Outgoing[1])
	}
	if got.Outgoing[1].Text != "- [src/main.go](src/main.go)" {
		t.Errorf("text = %q", got.Outgoing[1].Text)
	}

	reverse := buildReferences(files, "src/main.go", 0, standardReferenceLimits)
	if reverse.Line != 0 {
		t.Errorf("line = %d，想要回显 0", reverse.Line)
	}
	if len(reverse.Incoming) != 1 {
		t.Fatalf("incoming = %+v，想要 1 条", reverse.Incoming)
	}
	if reverse.Incoming[0].Path != "README.md" || reverse.Incoming[0].Line != 3 || reverse.Incoming[0].Kind != "link" {
		t.Errorf("incoming[0] = %+v", reverse.Incoming[0])
	}
}

func TestReferencesGoModuleImport(t *testing.T) {
	files := map[string][]byte{
		"go.mod":           []byte("module demo\n\ngo 1.25.0\n"),
		"src/main.go":      []byte("package main\n\nimport \"demo/pkg/util\"\n"),
		"pkg/util/util.go": []byte("package util\n"),
	}
	got := buildReferences(files, "src/main.go", 0, standardReferenceLimits)
	if len(got.Outgoing) != 1 {
		t.Fatalf("outgoing = %+v，想要 1 条", got.Outgoing)
	}
	item := got.Outgoing[0]
	if item.Path != "pkg/util/util.go" || item.Line != 3 || item.Kind != "import" {
		t.Errorf("outgoing[0] = %+v", item)
	}
}

func TestReferencesParentPath(t *testing.T) {
	files := map[string][]byte{
		"notes/todo.md": []byte("[main](../src/main.go)\n"),
		"src/main.go":   []byte("package main\n"),
	}
	got := buildReferences(files, "notes/todo.md", 0, standardReferenceLimits)
	if len(got.Outgoing) != 1 || got.Outgoing[0].Path != "src/main.go" {
		t.Fatalf("outgoing = %+v", got.Outgoing)
	}
}

func TestReferencesDeduplicate(t *testing.T) {
	files := map[string][]byte{
		"README.md":   []byte("- [src/main.go](src/main.go) src/main.go\n"),
		"src/main.go": []byte("package main\n"),
	}
	got := buildReferences(files, "README.md", 0, standardReferenceLimits)
	if len(got.Outgoing) != 1 {
		t.Fatalf("outgoing = %+v，想要去重后 1 条", got.Outgoing)
	}
	if got.Outgoing[0].Path != "src/main.go" || got.Outgoing[0].Line != 1 {
		t.Errorf("outgoing[0] = %+v", got.Outgoing[0])
	}
}

func TestReferencesIgnoreURLsAndMissing(t *testing.T) {
	files := map[string][]byte{
		"README.md": []byte(
			"[web](https://example.com/a.md)\n" +
				"[mail](mailto:a@b)\n" +
				"[anchor](#top)\n" +
				"[data](data:text/plain,x)\n" +
				"[missing](nope.md)\n" +
				"[escape](../../src/main.go)\n" +
				"http://example.com/src/main.go\n",
		),
		"src/main.go": []byte("package main\n"),
	}
	got := buildReferences(files, "README.md", 0, standardReferenceLimits)
	if len(got.Outgoing) != 0 {
		t.Fatalf("outgoing = %+v，想要空", got.Outgoing)
	}
}

func TestReferencesLimits(t *testing.T) {
	t.Run("refs", func(t *testing.T) {
		files := map[string][]byte{
			"a.md": []byte("[b](b.md)\n[c](c.md)\n[d](d.md)\n"),
			"b.md": []byte("# B\n"),
			"c.md": []byte("# C\n"),
			"d.md": []byte("# D\n"),
		}
		limits := standardReferenceLimits
		limits.refs = 2
		got := buildReferences(files, "a.md", 0, limits)
		if len(got.Outgoing) != 2 {
			t.Fatalf("outgoing = %+v，想要截到 2 条", got.Outgoing)
		}
		if !got.Truncated {
			t.Error("truncated = false，想要 true")
		}
	})

	t.Run("files", func(t *testing.T) {
		files := map[string][]byte{
			"a.md": []byte("[b](b.md)\n"),
			"b.md": []byte("[c](c.md)\n"),
			"c.md": []byte("# C\n"),
		}
		limits := standardReferenceLimits
		limits.files = 2
		got := buildReferences(files, "a.md", 0, limits)
		if !got.Truncated {
			t.Error("truncated = false，想要 true")
		}
		if len(got.Outgoing) != 1 || got.Outgoing[0].Path != "b.md" {
			t.Errorf("outgoing = %+v", got.Outgoing)
		}
	})

	t.Run("bytes", func(t *testing.T) {
		a := []byte("[b](b.md)\n")
		files := map[string][]byte{
			"a.md": a,
			"b.md": []byte("# B\n"),
		}
		limits := standardReferenceLimits
		limits.bytes = len(a)
		got := buildReferences(files, "a.md", 0, limits)
		if !got.Truncated {
			t.Error("truncated = false，想要 true")
		}
	})

	t.Run("text", func(t *testing.T) {
		files := map[string][]byte{
			"a.md": []byte("[b](b.md) " + strings.Repeat("x", 200) + "\n"),
			"b.md": []byte("# B\n"),
		}
		got := buildReferences(files, "a.md", 0, standardReferenceLimits)
		if len(got.Outgoing) != 1 {
			t.Fatalf("outgoing = %+v", got.Outgoing)
		}
		if n := utf8.RuneCountInString(got.Outgoing[0].Text); n != refMaxTextRunes {
			t.Errorf("text runes = %d，想要 %d", n, refMaxTextRunes)
		}
	})
}

func TestReferencesHTTP(t *testing.T) {
	server, root := newTestServer(t)
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "# Demo\n\n- [src/main.go](src/main.go)\n- [notes/todo.md](notes/todo.md)\n")
	write("src/main.go", "package main\n")
	write("notes/todo.md", "# TODO\n")

	handler := server.Handler()
	rec := get(t, handler, "/api/references?path=README.md&line=7")
	if rec.Code != http.StatusOK {
		t.Fatalf("状态 = %d：%s", rec.Code, rec.Body.String())
	}
	var got referencesResponse
	decodeJSON(t, rec, &got)
	if got.Path != "README.md" || got.Line != 7 || len(got.Outgoing) != 2 {
		t.Fatalf("response = %+v", got)
	}
	body := rec.Body.String()
	if strings.Contains(body, root) || strings.Contains(body, filepath.ToSlash(root)) {
		t.Errorf("响应泄露了宿主绝对路径：%s", body)
	}
	for _, item := range append(got.Outgoing, got.Incoming...) {
		if filepath.IsAbs(item.Path) || strings.HasPrefix(item.Path, "/") || strings.Contains(item.Path, ":") {
			t.Errorf("引用路径不是世界相对路径：%q", item.Path)
		}
	}

	rec = get(t, handler, "/api/references?path=src/main.go")
	var reverse referencesResponse
	decodeJSON(t, rec, &reverse)
	if len(reverse.Incoming) != 1 || reverse.Incoming[0].Path != "README.md" {
		t.Errorf("incoming = %+v", reverse.Incoming)
	}

	if rec := get(t, handler, "/api/references"); rec.Code != http.StatusBadRequest {
		t.Errorf("缺 path 状态 = %d，想要 400", rec.Code)
	}
	if rec := get(t, handler, "/api/references?path=nope.md"); rec.Code != http.StatusNotFound {
		t.Errorf("不存在状态 = %d，想要 404", rec.Code)
	}
	if rec := get(t, handler, "/api/references?path=src"); rec.Code != http.StatusBadRequest {
		t.Errorf("目录状态 = %d，想要 400", rec.Code)
	}
	if rec := get(t, handler, "/api/references?path=README.md&line=0"); rec.Code != http.StatusBadRequest {
		t.Errorf("line=0 状态 = %d，想要 400", rec.Code)
	}
	if rec := get(t, handler, "/api/references?path=README.md&line=x"); rec.Code != http.StatusBadRequest {
		t.Errorf("line=x 状态 = %d，想要 400", rec.Code)
	}
}
