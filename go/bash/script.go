package bash

// 解析：一段脚本 → 原子指令列表。
//
// 一行里的 `;`、`&&`、`||` 在这一层拆开，拆出来的每一段是一个原子。
// **整段先解析完再执行**：有一行认不出就一条都不跑（v1 的 F08）。跑一半才
// 发现第 3 行不认识，世界就留下了改了却没人知道的东西。
//
// 跳过规则照 bash 的左结合求值：记着「上一段执行的结果」，遇到 && 且失败、
// 或遇到 || 且成功，就跳过这一段。被跳过的段不改变这个结果。

import (
	"fmt"
	"strings"
)

// Op 是段与段之间的连接。
type Op int

const (
	// OpStart 是第一段：无条件执行。
	OpStart Op = iota
	// OpSeq 是 `;`：上一段成败都接着跑。
	OpSeq
	// OpAnd 是 `&&`：上一段失败就停。
	OpAnd
	// OpOr 是 `||`：上一段成功就跳过这一段。
	OpOr
)

func (o Op) String() string {
	switch o {
	case OpAnd:
		return "&&"
	case OpOr:
		return "||"
	case OpSeq:
		return ";"
	}
	return ""
}

// Atom 是一条原子指令：一个可执行段。
type Atom struct {
	// Line 是源行（整行）：报错要指得回去。
	Line string
	// Text 是这一段在源行里的原文，也是入链的命令。
	Text string
	// Op 是与前一段的连接；第一段是 OpStart。
	Op Op
	// Step 是被拦截的指令；External 非空表示交给白名单里的外部程序。
	Step     *step
	External []string
	// Env 是 `NAME=value cmd` 前缀里的环境变量（只对外部程序生效）。
	Env []string
}

// Write 报告这个原子会不会改世界。只读原子不占写锁，这是并发模型的前提。
func (a Atom) Write() bool {
	if a.External != nil {
		return true
	}
	if a.Step == nil {
		return false
	}
	return a.Step.write()
}

// Script 是一整段脚本。
type Script struct {
	Atoms []Atom
}

// ParseScript 解析整段脚本。空行与 # 开头的行跳过。
func ParseScript(text string) (*Script, error) {
	script := &Script{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		tokens, err := Split(line)
		if err != nil {
			return nil, &ScriptError{Line: line, Reason: err.Error()}
		}
		if err := rejectFD(tokens); err != nil {
			return nil, &ScriptError{Line: line, Reason: err.Error()}
		}
		atoms, err := cutSegments(line, tokens)
		if err != nil {
			return nil, &ScriptError{Line: line, Reason: err.Error()}
		}
		script.Atoms = append(script.Atoms, atoms...)
	}
	return script, nil
}

// ScriptError 是一行认不出时的错误：带上那一行，模型才知道该改哪。
type ScriptError struct {
	Line   string
	Reason string
}

func (e *ScriptError) Error() string {
	return e.Line + ": " + e.Reason
}

// cutSegments 按 ; && || 把一行的 token 切成段。
func cutSegments(line string, tokens []Token) ([]Atom, error) {
	runes := []rune(line)
	var atoms []Atom
	op := OpStart
	start, startPos := 0, 0
	for index, token := range tokens {
		next, ok := operatorOf(token.Kind)
		if !ok {
			continue
		}
		if index == start {
			// 操作符前面没有命令：`&& a`、`a && && b`。
			blame := next
			if len(atoms) > 0 {
				blame = op
			}
			return nil, fmt.Errorf("%s needs a command before it", blame)
		}
		atom, err := newAtom(line, segmentText(runes, startPos, token.Pos), op, tokens[start:index])
		if err != nil {
			return nil, err
		}
		atoms = append(atoms, atom)
		op, start, startPos = next, index+1, token.Pos+len([]rune(next.String()))
	}
	if start == len(tokens) {
		return nil, fmt.Errorf("%s needs a command after it", op)
	}
	atom, err := newAtom(line, segmentText(runes, startPos, len(runes)), op, tokens[start:])
	if err != nil {
		return nil, err
	}
	return append(atoms, atom), nil
}

// segmentText 把源行的一个区间切出来。操作符是未加引号的，所以下标可信。
func segmentText(runes []rune, from, to int) string {
	if from < 0 {
		from = 0
	}
	if to > len(runes) {
		to = len(runes)
	}
	if from >= to {
		return ""
	}
	return strings.TrimSpace(string(runes[from:to]))
}

func operatorOf(kind Kind) (Op, bool) {
	switch kind {
	case And:
		return OpAnd, true
	case Or:
		return OpOr, true
	case Semi:
		return OpSeq, true
	}
	return OpStart, false
}

// newAtom 把一段 token 变成原子：先看是不是白名单里的外部程序。
func newAtom(line, text string, op Op, tokens []Token) (Atom, error) {
	if args, env, ok := externalArgs(tokens); ok {
		return Atom{Line: line, Text: text, Op: op, External: args, Env: env}, nil
	}
	parsed, err := parseTokens(tokens)
	if err != nil {
		return Atom{}, err
	}
	return Atom{Line: line, Text: text, Op: op, Step: parsed}, nil
}
