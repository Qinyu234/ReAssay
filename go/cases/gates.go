package cases

import (
	"fmt"
	"strings"

	"reassay/bash"
)

var refusedPrograms = map[string]string{
	"python":  "用 python3，或者 uv run（uv 自己解析解释器）",
	"py":      "用 python3，或者 uv run",
	"pip":     "用 uv",
	"pip3":    "用 uv",
	"dotnet":  "不在支持范围（六种工具链之外）",
	"swift":   "不在支持范围（六种工具链之外）",
	"kotlinc": "不在支持范围（六种工具链之外）",
	"mvn":     "Java 只用 javac/java",
	"gradle":  "Java 只用 javac/java",
	"make":    "不在支持范围；直接写编译命令",
	"cmake":   "不在支持范围；直接写编译命令",
	"gcc":     "C/C++ 只用 clang",
	"g++":     "C/C++ 只用 clang",
	"bun":     "TypeScript 用 node",
	"deno":    "TypeScript 用 node",
	"curl":    "用例不该联网",
}

var shellKeywords = map[string]bool{
	"if": true, "elseif": true, "else": true, "then": true, "fi": true,
	"exit": true, "return": true, "foreach": true, "while": true, "for": true,
	"true": true, "false": true, "write-output": true, "write-error": true,
}

func checkGateToolchains(dirs []string) error {
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		if err := checkOneCommand(plan.ID, "gate", plan.Gate.Command, true); err != nil {
			return err
		}
		for index, step := range plan.Steps {
			where := fmt.Sprintf("第 %d 步（%s）", index+1, step.Tool)
			if err := checkOneCommand(plan.ID, where, step.Command, false); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkOneCommand(id, where, text string, strict bool) error {
	for _, program := range programs(text) {
		if strings.HasPrefix(program, "./") || strings.HasPrefix(program, ".\\") {
			continue
		}
		name := programName(program)
		if reason, refused := refusedPrograms[name]; refused {
			return fmt.Errorf("%s 的%s用了 %s：%s（白名单见 go/bash/toolchains_test.go）", id, where, name, reason)
		}
		if strict && !bash.Supported(name) {
			return fmt.Errorf("%s 的%s用了 %s：它不在白名单（六种工具链 + 效果程序）里", id, where, name)
		}
	}
	return nil
}

func programName(program string) string {
	if index := strings.LastIndexAny(program, `/\`); index >= 0 {
		program = program[index+1:]
	}
	lower := strings.ToLower(program)
	for _, suffix := range []string{".exe", ".cmd", ".bat", ".ps1"} {
		if strings.HasSuffix(lower, suffix) {
			return program[:len(program)-len(suffix)]
		}
	}
	return program
}

func programs(text string) []string {
	segments := splitSegments(text)
	out := make([]string, 0, len(segments))
	for _, segment := range segments {
		if program, ok := firstProgram(segment); ok {
			out = append(out, program)
		}
	}
	return out
}

func splitSegments(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case ';', '|', '&', '\n':
			return true
		}
		return false
	})
}

func firstProgram(segment string) (string, bool) {
	fields := strings.FieldsFunc(segment, func(r rune) bool {
		switch r {
		case ' ', '\t', '(', ')', '{', '}', '"', '\'':
			return true
		}
		return false
	})
	for _, field := range fields {
		word := strings.TrimSpace(field)
		if word == "" {
			continue
		}
		if strings.Contains(word, "=") || strings.HasPrefix(word, "-") ||
			strings.HasPrefix(word, "$") || shellKeywords[strings.ToLower(word)] {
			continue
		}
		if isNumber(word) {
			continue
		}
		return word, true
	}
	return "", false
}

func isNumber(word string) bool {
	digits := 0
	for _, r := range word {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r == '.':
		default:
			return false
		}
	}
	return digits > 0
}

func supportedToolchain(token string) bool { return bash.Supported(token) }
