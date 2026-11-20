// Package bash 是**被拦截的 bash**：切词、解析、降级成 world 的指令。
//
// 它不执行任何程序，也不调用系统 shell。认不出的构造一律拒绝——
// 放过它们就等于放过真 shell。
package bash

import (
	"errors"
	"fmt"
	"strings"
)

// rejectFD 拒绝 `2>` 这种紧贴着重定向的数字。
//
// 不拒绝的话它会被读成「数字 2 是 echo 的参数」，于是 `echo hi 2> a.txt`
// 往文件里写 "hi 2\n"，而真 bash 写的是 "hi\n"、把 stderr 丢掉。
// 悄悄改语义比报错糟得多：模型会以为自己拿到了 stderr。
func rejectFD(tokens []Token) error {
	for index, token := range tokens {
		if token.Kind != Redirect && token.Kind != RedirectAppend {
			continue
		}
		if index == 0 {
			continue
		}
		prev := tokens[index-1]
		// 贴着（End 正好接上重定向的位置）才是 fd；空开的 `2 > f` 是普通参数。
		if prev.Kind == Word && prev.End == token.Pos && isAllDigits(prev.Text) {
			return fmt.Errorf("fd redirect %s> is not supported; only stdout redirection is intercepted", prev.Text)
		}
	}
	return nil
}

// isAllDigits 判断这个词是不是纯数字的描述符。
func isAllDigits(text string) bool {
	if text == "" {
		return false
	}
	for _, ch := range text {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// Kind 是词法单元的种类。
type Kind int

const (
	// Word 是已解引号、已处理转义的普通词。
	Word Kind = iota
	// Redirect 是未加引号的 `>`。
	Redirect
	// RedirectAppend 是未加引号的 `>>`。
	RedirectAppend
	// Pipe 是未加引号的 `|`。
	Pipe
	// And 是 `&&`：前一段失败就停。
	And
	// Or 是 `||`：前一段成功就跳过。
	Or
	// Semi 是 `;`：无论成败都接着跑。
	Semi
	// LParen / RParen 是未加引号的 `(` 与 `)`：子 shell 的边界。
	LParen
	RParen
	// LBrace / RBrace 是未加引号的 `{` 与 `}`：花括号组的边界。
	LBrace
	RBrace
	// Bang 是命令位置上的 `!`：取反退出码。
	Bang
)

// Token 是一个词法单元。只有 Word 带 Text；只有操作符带 Pos（在源行里的
// rune 下标），用来把源行切回原文。
type Token struct {
	Kind Kind
	Text string
	Pos  int
	// End 是这个词在源行里的结束位置（不含）。用来判断 `2>` 这种
	// 紧贴着重定向的数字：贴着的数字是 fd，空开的数字是普通参数。
	End int
}

var (
	errSingle     = errors.New("unbalanced single quote")
	errDouble     = errors.New("unbalanced double quote")
	errBackslash  = errors.New("trailing backslash")
	errFreeShell  = errors.New("free-shell construct rejected; intercepted bash only")
	errBackground = errors.New("background & is not supported; write `a && b` or two lines")
)

// Split 切分一行。只切分，不展开：变量、通配、命令替换都不在范围内；
// 未加引号的 `$(`、反引号、裸 `&` 一律拒绝。
//
// 规则（POSIX 子集）：
//   - 未加引号的空白分词，连续空白折叠；空行＝空序列；
//   - '...' 全字面、无转义；"..." 除 \" 与 \\ 外全字面；
//   - 引号外的反斜杠转义下一个字符（含空格）；
//   - "" 与 ” 产生空词（echo "" 打一行空行）；
//   - 未加引号的 > 与 >> 是重定向 token，加引号的按字面进词；
//   - 未加引号的 | 是管道 token；|| 是或，&& 与，; 是顺序；
//   - 未加引号的 ( 与 ) 是子 shell 的边界，任何时候都是 token；
//   - 命令最前面的 ! 是取反 token；`!!` 留给解析层拒绝；
//   - { 只在命令位置、且前后是边界时才是 token（否则是普通字）；
//     } 在前后是边界时是 token；
//   - 不配对的引号、结尾悬空的反斜杠一律报错。
func Split(line string) ([]Token, error) {
	var tokens []Token
	var word strings.Builder
	inWord := false
	wordStart := 0
	// head 表示「还在一条命令的最前面，一个词都没写」。`!` 与 `{` 只有
	// 在这个位置才是 shell 的记号，否则是普通字符（`echo hi!`、`a{b}`）。
	head := true

	rs := []rune(line)
	flush := func(end int) {
		if !inWord {
			return
		}
		tokens = append(tokens, Token{Kind: Word, Text: word.String(), Pos: wordStart, End: end})
		word.Reset()
		inWord = false
		head = false
	}
	beginWord := func(at int) {
		if !inWord {
			inWord = true
			wordStart = at
		}
	}
	peek := func(i int) (rune, bool) {
		if i+1 < len(rs) {
			return rs[i+1], true
		}
		return 0, false
	}
	// standalone 判断位置 i 的字符是否被边界包着：起点、空白、算子或括号。
	standalone := func(i int) bool {
		if i > 0 && !boundary(rs[i-1]) {
			return false
		}
		if i+1 < len(rs) && !boundary(rs[i+1]) {
			return false
		}
		return true
	}

	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == ' ' || c == '\t':
			flush(i)
		case c == '>':
			flush(i)
			if next, ok := peek(i); ok && next == '>' {
				i++
				tokens = append(tokens, Token{Kind: RedirectAppend, Pos: i})
			} else {
				tokens = append(tokens, Token{Kind: Redirect, Pos: i})
			}
			head = false
		case c == '\'':
			beginWord(i)
			for {
				i++
				if i >= len(rs) {
					return nil, errSingle
				}
				if rs[i] == '\'' {
					break
				}
				word.WriteRune(rs[i])
			}
		case c == '"':
			beginWord(i)
			for {
				i++
				if i >= len(rs) {
					return nil, errDouble
				}
				if rs[i] == '"' {
					break
				}
				if rs[i] != '\\' {
					word.WriteRune(rs[i])
					continue
				}
				i++
				if i >= len(rs) {
					return nil, errBackslash
				}
				switch rs[i] {
				case '"':
					word.WriteRune('"')
				case '\\':
					word.WriteRune('\\')
				default:
					word.WriteRune('\\')
					word.WriteRune(rs[i])
				}
			}
		case c == '\\':
			beginWord(i)
			i++
			if i >= len(rs) {
				return nil, errBackslash
			}
			word.WriteRune(rs[i])
		case c == '(':
			flush(i)
			tokens = append(tokens, Token{Kind: LParen, Pos: i})
			head = true
		case c == ')':
			flush(i)
			tokens = append(tokens, Token{Kind: RParen, Pos: i})
			head = false
		case c == '!' && head && standalone(i):
			flush(i)
			tokens = append(tokens, Token{Kind: Bang, Pos: i})
		case c == '{' && head && standalone(i):
			flush(i)
			tokens = append(tokens, Token{Kind: LBrace, Pos: i})
			head = true
		case c == '}' && standalone(i):
			flush(i)
			tokens = append(tokens, Token{Kind: RBrace, Pos: i})
			head = false
		case c == '|':
			flush(i)
			if next, ok := peek(i); ok && next == '|' {
				tokens = append(tokens, Token{Kind: Or, Pos: i})
				i++
			} else {
				tokens = append(tokens, Token{Kind: Pipe, Pos: i})
			}
			head = true
		case c == '&':
			flush(i)
			if next, ok := peek(i); ok && next == '&' {
				tokens = append(tokens, Token{Kind: And, Pos: i})
				i++
				head = true
				continue
			}
			// 裸 & 是后台执行，不是文件名的一部分；当成词就是在悄悄改语义。
			return nil, errBackground
		case c == ';':
			flush(i)
			tokens = append(tokens, Token{Kind: Semi, Pos: i})
			head = true
		// $ 只有后面跟展开起始符时才是特殊字符（$(, ${, $NAME…）；
		// $ 后面是 / 或空格时 bash 也当字面量，这里照做。
		case c == '$' && i+1 < len(rs) && isExpansionStart(rs[i+1]):
			return nil, errFreeShell
		case c == '`':
			return nil, errFreeShell
		default:
			beginWord(i)
			word.WriteRune(c)
		}
	}
	flush(len(rs))
	return tokens, nil
}

// boundary 判断一个字符能不能把 `!` / `{` / `}` 与旁边的词隔开。
func boundary(ch rune) bool {
	return strings.ContainsRune(" \t;|&(){}!", ch)
}

// isExpansionStart 判断 bash 里 $ 后面跟哪些字符才算展开起始
// （$(, ${, $NAME, $?, $#…）。s/$/x/ 的 $、行尾的 $ 在 bash 里是字面量。
func isExpansionStart(ch rune) bool {
	if ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
		return true
	}
	return strings.ContainsRune("(_{#?@*!$-)", ch)
}
