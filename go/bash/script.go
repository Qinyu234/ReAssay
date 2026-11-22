package bash

// 解析：一段脚本 → 原子指令列表。
//
// 一行里的 `;`、`&&`、`||` 在这一层拆开，拆出来的每一段是一个原子。
// **整段先解析完再执行**：有一行认不出就一条都不跑（v1 的 F08）。跑一半才
// 发现第 3 行不认识，世界就留下了改了却没人知道的东西。
//
// 跳过规则照 bash 的左结合求值：记着「上一段执行的结果」，遇到 && 且失败、
// 或遇到 || 且成功，就跳过这一段。被跳过的段不改变这个结果。
//
// 复合命令（`( ... )`、`{ ... ; }`）也拆成一条条原子，顺序执行：
// 逆元作用在**已执行序列**上，所以链里每个原子单独一条记录、共享一个 group。
// 复合命令的作用域（视角是否回退、`!` 是否取反整组）挂在两条隐藏信息上：
// 第一段的 enters 和末尾标记的 leave。标记本身只读、不入链。

import (
	"fmt"
	"strings"
)

// maxNesting 是复合命令的最大嵌套层数。超了报错，不靠递归深度兜底。
const maxNesting = 8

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

	// negate 是段首的 `!`：只反转退出码，不改世界，也不改逆元。
	negate bool
	// enters 是这个原子开启的复合作用域。第一条原子要把当前视角存进去。
	enters []*scope
	// leave 非空表示这是一条作用域结束标记：不入链、不读世界，只回传
	// 退出码（必要时回退视角）。
	leave *scope
	// scope 是这个原子所属的最内层复合作用域：退出码要沿着它往上记，
	// 组的结束标记才知道「最后执行的那条」是什么结果。
	scope *scope
	// state 是同一次解析出来的全部原子共享的「上一次执行结果」。作用域
	// 没进入（整组被 &&/|| 跳过）时，结束标记靠它做到**透明**：原样回传
	// 上一次的结果，不改变后面 &&/|| 的判断。
	state *scriptState
}

// scope 是一条复合命令的运行期账本。
type scope struct {
	parent   *scope
	base     string // 进入时的视角（子 shell 退出要回到这里）
	entered  bool
	negate   bool // `! ( ... )` / `! { ... ; }`：取反整组
	subshell bool // `( )` 回退视角；`{ }` 不回退
	lastExit int
	lastErr  error
}

// scriptState 是一条脚本的「上一次执行结果」。
type scriptState struct {
	lastExit int
	lastErr  error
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
	state := &scriptState{}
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
		atoms, err := cutLine(line, tokens, state)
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

// parser 在一行的 token 上递归下降。分组用括号/花括号的嵌套表达，
// 同一层里用 ; && || 连接。
type parser struct {
	line   string
	runes  []rune
	tokens []Token
	index  int
	state  *scriptState
}

// cutLine 把一行的 token 变成原子列表。
func cutLine(line string, tokens []Token, state *scriptState) ([]Atom, error) {
	p := &parser{line: line, runes: []rune(line), tokens: tokens, state: state}
	return p.parseList(0, 0, nil, 0)
}

// parseList 解析一层命令表，直到 close（0 表示行尾）。
//
// 返回时 close 本身不消费：调用方负责吃掉它并检查该有的收尾符号。
func (p *parser) parseList(depth int, close Kind, current *scope, segStart int) ([]Atom, error) {
	var atoms []Atom
	op := OpStart
	for {
		if p.index >= len(p.tokens) {
			if close != 0 {
				return nil, unclosedError(close)
			}
			return atoms, nil
		}
		token := p.tokens[p.index]
		if close != 0 && token.Kind == close {
			return atoms, nil
		}
		switch token.Kind {
		case RParen:
			return nil, fmt.Errorf(") without matching (")
		case RBrace:
			return nil, fmt.Errorf("} without matching {")
		case Semi:
			return nil, fmt.Errorf("; needs a command before it")
		case And:
			return nil, fmt.Errorf("&& needs a command before it")
		case Or:
			return nil, fmt.Errorf("|| needs a command before it")
		case Pipe:
			return nil, fmt.Errorf("| needs a command before it")
		}

		// `!` 只作用于紧跟其后的那一段。`!!` 在 bash 里是历史展开，
		// 不在这个词表里：直接拒绝，不猜用户想要双重取反。
		negate := false
		if token.Kind == Bang {
			negate = true
			segStart = token.Pos
			p.index++
			if p.index >= len(p.tokens) {
				return nil, fmt.Errorf("! needs a command after it")
			}
			if p.tokens[p.index].Kind == Bang {
				return nil, fmt.Errorf("!! is not supported; ! takes exactly one command")
			}
			token = p.tokens[p.index]
		}

		var segment []Atom
		switch token.Kind {
		case LParen:
			group, err := p.parseGroup(depth, op, negate, current, RParen)
			if err != nil {
				return nil, err
			}
			segment = group
		case LBrace:
			group, err := p.parseGroup(depth, op, negate, current, RBrace)
			if err != nil {
				return nil, err
			}
			segment = group
		case Redirect, RedirectAppend:
			return nil, fmt.Errorf("redirect needs a stdout command")
		default:
			start := p.index
			for p.index < len(p.tokens) && !breaksSegment(p.tokens[p.index].Kind) {
				p.index++
			}
			end := p.index
			endPos := len(p.runes)
			if end < len(p.tokens) {
				endPos = p.tokens[end].Pos
				switch p.tokens[end].Kind {
				case LParen:
					return nil, fmt.Errorf("( must start a command: put it after ;, &&, || or at the start")
				case LBrace:
					return nil, fmt.Errorf("{ must start a command: put it after ;, &&, || or at the start")
				}
			}
			atom, err := newAtom(p.line, segmentText(p.runes, segStart, endPos), op, p.tokens[start:end])
			if err != nil {
				return nil, err
			}
			atom.scope = current
			atom.state = p.state
			atom.negate = negate
			segment = []Atom{atom}
		}
		atoms = append(atoms, segment...)

		if p.index >= len(p.tokens) {
			if close != 0 {
				return nil, unclosedError(close)
			}
			return atoms, nil
		}
		token = p.tokens[p.index]
		if close != 0 && token.Kind == close {
			return atoms, nil
		}
		nextOp, ok := operatorOf(token.Kind)
		if !ok {
			switch token.Kind {
			case Pipe:
				return nil, fmt.Errorf("a group cannot be a pipe stage; put the pipe inside the group")
			case RParen:
				return nil, fmt.Errorf(") without matching (")
			case RBrace:
				return nil, fmt.Errorf("} without matching {")
			}
			return nil, fmt.Errorf("%s is not a command separator", tokenName(token.Kind))
		}
		p.index++
		if p.index >= len(p.tokens) {
			if close != 0 {
				// 组没闭合：交给 parseGroup 报 unclosed，而不是怪 `;`。
				return atoms, nil
			}
			return nil, fmt.Errorf("%s needs a command after it", nextOp)
		}
		// 收尾的 `;`：`( a; )` 与 `{ a; }` 都合法。`&&` / `||` 不行。
		if close != 0 && p.tokens[p.index].Kind == close {
			if token.Kind != Semi {
				return nil, fmt.Errorf("%s needs a command after it", nextOp)
			}
			return atoms, nil
		}
		op = nextOp
		segStart = token.Pos + len([]rune(nextOp.String()))
	}
}

// parseGroup 解析一个复合命令：吃掉开符，解析内部命令表，吃掉闭符，
// 再补一条只读的结束标记。标记是「整组结果」唯一能传给 filesystem 的地方：
// `&&` / `||` 只看它。
func (p *parser) parseGroup(depth int, op Op, negate bool, current *scope, close Kind) ([]Atom, error) {
	if depth >= maxNesting {
		return nil, fmt.Errorf("nesting depth exceeds %d levels", maxNesting)
	}
	opener := p.tokens[p.index]
	p.index++
	inner := &scope{parent: current, negate: negate, subshell: opener.Kind == LParen}
	atoms, err := p.parseList(depth+1, close, inner, opener.Pos+1)
	if err != nil {
		return nil, err
	}
	if p.index >= len(p.tokens) || p.tokens[p.index].Kind != close {
		return nil, unclosedError(close)
	}
	if len(atoms) == 0 {
		return nil, fmt.Errorf("%s needs at least one command", groupName(close))
	}
	// 花括号组结尾的 `;` 是语法要求（bash 如此），必须与 `}` 分开写。
	if close == RBrace && (p.index == 0 || p.tokens[p.index-1].Kind != Semi) {
		return nil, fmt.Errorf("brace group needs ';' before '}'")
	}
	p.index++
	atoms[0].Op = op
	atoms[0].enters = append(atoms[0].enters, inner)
	marker := Atom{
		Line:  p.line,
		Text:  closerName(close),
		Op:    OpSeq,
		leave: inner,
		scope: current,
		state: p.state,
	}
	return append(atoms, marker), nil
}

// breaksSegment 判断一个 token 是否结束当前简单段。
// 管道和重定向属于段内部，不在这里断开。
func breaksSegment(kind Kind) bool {
	switch kind {
	case Semi, And, Or, LParen, RParen, LBrace, RBrace:
		return true
	}
	return false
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

// tokenName 给报错用的可读名字。
func tokenName(kind Kind) string {
	switch kind {
	case Word:
		return "word"
	case Redirect:
		return ">"
	case RedirectAppend:
		return ">>"
	case Pipe:
		return "|"
	case And:
		return "&&"
	case Or:
		return "||"
	case Semi:
		return ";"
	case LParen:
		return "("
	case RParen:
		return ")"
	case LBrace:
		return "{"
	case RBrace:
		return "}"
	case Bang:
		return "!"
	}
	return "token"
}

func openerName(close Kind) string {
	if close == RBrace {
		return "{"
	}
	return "("
}

func closerName(close Kind) string {
	if close == RBrace {
		return "}"
	}
	return ")"
}

func groupName(close Kind) string {
	if close == RBrace {
		return "brace group"
	}
	return "paren group"
}

func unclosedError(close Kind) error {
	return fmt.Errorf("unclosed %s: missing %s", openerName(close), closerName(close))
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
