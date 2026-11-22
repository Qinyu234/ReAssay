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
	path := filepath.Join("..", "..", "core", "FILESYSTEM.md")
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读不到语义文档：%v", err)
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
			t.Errorf("动词 %s 不在 core/FILESYSTEM.md 里", verb)
		}
	}
	for _, verb := range PipeVerbs() {
		if !documented(doc, verb) {
			t.Errorf("管道动词 %s 不在 core/FILESYSTEM.md 里", verb)
		}
	}
	for _, operator := range Operators() {
		if !documented(doc, operator) {
			t.Errorf("算子 %s 不在 core/FILESYSTEM.md 里", operator)
		}
	}
	for _, kind := range world.Kinds() {
		if !documented(doc, string(kind)) {
			t.Errorf("指令种类 %s 不在 core/FILESYSTEM.md 里", kind)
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
			t.Errorf("动词 %s 没有样例脚本", verb)
			continue
		}
		if _, err := ParseScript(script); err != nil {
			t.Errorf("动词 %s 的样例 %q 解析失败：%v", verb, script, err)
		}
	}
}

func TestPipeVerbsParse(t *testing.T) {
	args := map[string]string{"grep": " x", "cut": " -f 1"}
	for _, verb := range PipeVerbs() {
		script := "cat a.txt | " + verb + args[verb]
		if _, err := ParseScript(script); err != nil {
			t.Errorf("管道动词 %s 解析失败：%v", verb, err)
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
			t.Errorf("%q 应当被拒绝，却解析通过了", script)
		}
	}
}
