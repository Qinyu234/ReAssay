package bash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/world"
)

func semanticsDoc(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "docs", "ARCHITECTURE.md")
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read the semantics document: %v", err)
	}
	return string(bytes)
}

func documented(doc, name string) bool {
	if strings.Contains(doc, "`"+name+"`") {
		return true
	}
	for _, line := range strings.Split(doc, "\n") {
		if !strings.Contains(line, "`") {
			continue
		}
		parts := strings.Split(line, "`")
		for index := 1; index < len(parts); index += 2 {
			for _, field := range strings.Fields(parts[index]) {
				if field == name {
					return true
				}
			}
		}
	}
	return false
}

func TestVocabularyIsDocumented(t *testing.T) {
	doc := semanticsDoc(t)

	for _, verb := range Verbs() {
		if !documented(doc, verb) {
			t.Errorf("verb %s is not documented in docs/ARCHITECTURE.md", verb)
		}
	}
	for _, verb := range PipeVerbs() {
		if !documented(doc, verb) {
			t.Errorf("pipe verb %s is not documented in docs/ARCHITECTURE.md", verb)
		}
	}
	for _, operator := range Operators() {
		if !documented(doc, operator) {
			t.Errorf("operator %s is not documented in docs/ARCHITECTURE.md", operator)
		}
	}
	for _, kind := range world.Kinds() {
		if !documented(doc, string(kind)) {
			t.Errorf("instruction kind %s is not documented in docs/ARCHITECTURE.md", kind)
		}
	}
}

func samples() map[string]string {
	return map[string]string{
		"echo":  "echo hi > a.txt",
		"cat":   "cat a.txt",
		"ls":    "ls",
		"grep":  "grep x a.txt",
		"head":  "head -n 1 a.txt",
		"tail":  "tail -n 1 a.txt",
		"wc":    "wc -l a.txt",
		"find":  "find .",
		"diff":  "diff a.txt b.txt",
		"pwd":   "pwd",
		"touch": "touch a.txt",
		"rm":    "rm a.txt",
		"rmdir": "rmdir d",
		"mkdir": "mkdir d",
		"cp":    "cp a.txt b.txt",
		"mv":    "mv a.txt b.txt",
		"sed":   "sed -i s/a/b/ a.txt",
		"cd":    "cd sub",
	}
}

func TestEveryVerbParses(t *testing.T) {
	for _, verb := range Verbs() {
		script, ok := samples()[verb]
		if !ok {
			t.Errorf("verb %s has no sample script", verb)
			continue
		}
		if _, err := ParseScript(script); err != nil {
			t.Errorf("sample %q for verb %s failed to parse: %v", verb, script, err)
		}
	}
}

func TestPipeVerbsParse(t *testing.T) {
	args := map[string]string{"grep": " x", "cut": " -f 1"}
	for _, verb := range PipeVerbs() {
		script := "cat a.txt | " + verb + args[verb]
		if _, err := ParseScript(script); err != nil {
			t.Errorf("pipe verb %s failed to parse: %v", verb, err)
		}
	}
}

func TestDeniedStaysDenied(t *testing.T) {
	denied := []string{
		"a & b",
		"echo $(date)",
		"echo ${HOME}",
		"echo `date`",
		"echo hi 2> a.txt",
		"printf hi",
		"echo hi | tee a.txt",
	}
	for _, script := range denied {
		if _, err := ParseScript(script); err == nil {
			t.Errorf("%q should be rejected but parsed successfully", script)
		}
	}
}
