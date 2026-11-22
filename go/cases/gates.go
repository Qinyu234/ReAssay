package cases

// 用例只能用「声明支持的工具链」：gate 与步骤里真正被执行的程序，必须是
// go/bash 白名单里的六种之一。
//
// 为什么这条要放在用例包里：白名单说「只支持六种」，用例又说「我跑 make」，
// 两边一旦漂开，红的地方会是运行时的拒绝——而那看起来像「机器坏了」，不像
// 「有人用了没支持的东西」。这里先红，错误里直接点名是哪一格哪一条。
//
// 只看每一段命令的**第一个程序**，不扫全部词：`uv run --python 3.12 python -m
// unittest` 里的 `python` 是 uv 的参数（它自己解析解释器），不是宿主程序。

import (
	"fmt"
	"strings"

	"reassay/bash"
)

// refusedPrograms 是明确不支持、但很容易被顺手写进用例的程序。
//
// 精确到「真正会被执行的那个词」之后，这张表才有意义：它拦的是
// `make test`、`dotnet run`、`pip install` 这种，不是参数里的同名串。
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

// shellKeywords 是段首出现时不该被当成程序名的词（pwsh 的 if/exit 之类）。
var shellKeywords = map[string]bool{
	"if": true, "elseif": true, "else": true, "then": true, "fi": true,
	"exit": true, "return": true, "foreach": true, "while": true, "for": true,
	"true": true, "false": true, "write-output": true, "write-error": true,
}

// checkGateToolchains 检查每一格的 gate 与每个步骤里的程序。
func checkGateToolchains(dirs []string) error {
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		// gate 在真实 shell 里跑：每一段的程序都必须是受支持的工具链。
		if err := checkOneCommand(plan.ID, "gate", plan.Gate.Command, true); err != nil {
			return err
		}
		for index, step := range plan.Steps {
			where := fmt.Sprintf("第 %d 步（%s）", index+1, step.Tool)
			// 步骤跑在被拦截的 bash 里：内置命令（cat/sed/echo…）不是外部程序，
			// 这里只拦「明确不支持的外部程序」，别的交给运行时。
			if err := checkOneCommand(plan.ID, where, step.Command, false); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkOneCommand 把一条命令按 shell 分隔符切段，逐段看第一个程序。
//
// 程序写成绝对路径也要认（`C:\msys64\clang64\bin\clang.exe` 就是 clang）：
// 判的是「用的是哪个工具链」，不是「写在哪」。
func checkOneCommand(id, where, text string, strict bool) error {
	for _, program := range programs(text) {
		if strings.HasPrefix(program, "./") || strings.HasPrefix(program, ".\\") {
			// 工程自己的可执行文件：它读什么写在它自己里，这里管不到。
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

// programName 取路径的最后一段，并去掉 Windows 的 .exe/.cmd 后缀。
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

// programs 返回一条命令里每一段真正执行的程序名。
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

// splitSegments 按 `;` `|` `&` 与换行切段：每一段的第一个程序是独立执行的。
func splitSegments(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case ';', '|', '&', '\n':
			return true
		}
		return false
	})
}

// firstProgram 找一段里真正被执行的程序。
//
// 跳过：赋值（`NAME=value`）、关键字、旗标（`-x`）、变量（`$x`）、数字、
// 括号花括号留下的残渣。剩下的第一个词就是程序。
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

// isNumber 认 `0`、`1`、`3.12` 这类参数，它们不是程序。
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

// supportedToolchain 只给测试用：确认六种工具链各自有受支持的代表程序。
func supportedToolchain(token string) bool { return bash.Supported(token) }
