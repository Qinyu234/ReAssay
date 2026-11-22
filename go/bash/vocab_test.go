package bash

// 词表与文档、与解析器的三方核对。
//
// 这三份东西会漂：有人加了个动词、改了语义、忘了写文档。漂了之后
// core/FILESYSTEM.md 就成了一份骗人的账本，比没有更糟。

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/world"
)

// semanticsDoc 读回 core/FILESYSTEM.md。
func semanticsDoc(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "core", "FILESYSTEM.md")
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读不到语义文档：%v", err)
	}
	return string(bytes)
}

// documented 判断文档里是否用反引号列过这个名字（`name` 或 `name ` 也算）。
func documented(doc, name string) bool {
	if strings.Contains(doc, "`"+name+"`") {
		return true
	}
	// 表格里常写成 `echo X > p` 这种形式，名字得在反引号里出现一次。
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

// TestVocabularyIsDocumented 词表里每个动词、每种指令，文档都写过。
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

// samples 是每个动词的一段最小可用脚本。动词被删掉了，这里就红。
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

// TestEveryVerbParses 词表里每个动词都真的被解析器认识。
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

// TestPipeVerbsParse 管道动词在管道右端可用。
func TestPipeVerbsParse(t *testing.T) {
	args := map[string]string{"grep": " x", "cut": " -f 1"}
	for _, verb := range PipeVerbs() {
		script := "cat a.txt | " + verb + args[verb]
		if _, err := ParseScript(script); err != nil {
			t.Errorf("管道动词 %s 解析失败：%v", verb, err)
		}
	}
}

// TestDeniedStaysDenied 明确不接的语法必须继续被拒。这些是「拒绝优先」的证据。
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
