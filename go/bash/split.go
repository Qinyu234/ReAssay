// Package bash 是**被拦截的 bash**：切词、解析、降级成 world 的指令。
//
// 它不执行任何程序，也不调用系统 shell。认不出的构造一律拒绝——
// 放过它们就等于放过真 shell。
package bash

import (
	"errors"
	"strings"
)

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
)

// Token 是一个词法单元。只有 Word 带 Text；只有操作符带 Pos（在源行里的
// rune 下标），用来把源行切回原文。
type Token struct {
	Kind Kind
	Text string
	Pos  int
}

var (
	errSingle    = errors.New("unbalanced single quote")
	errDouble    = errors.New("unbalanced double quote")
	errBackslash = errors.New("trailing backslash")
	errFreeShell = errors.New("free-shell construct rejected; intercepted bash only")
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
//   - 不配对的引号、结尾悬空的反斜杠一律报错。
func Split(line string) ([]Token, error) {
	var tokens []Token
	var word strings.Builder
	inWord := false

	rs := []rune(line)
	flush := func() {
		if !inWord {
			return
		}
		tokens = append(tokens, Token{Kind: Word, Text: word.String()})
		word.Reset()
		inWord = false
	}
	peek := func(i int) (rune, bool) {
		if i+1 < len(rs) {
			return rs[i+1], true
		}
		return 0, false
	}

	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch {
		case c == ' ' || c == '\t':
			flush()
		case c == '>':
			flush()
			if next, ok := peek(i); ok && next == '>' {
				i++
				tokens = append(tokens, Token{Kind: RedirectAppend})
			} else {
				tokens = append(tokens, Token{Kind: Redirect})
			}
		case c == '\'':
			inWord = true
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
			inWord = true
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
			inWord = true
			i++
			if i >= len(rs) {
				return nil, errBackslash
			}
			word.WriteRune(rs[i])
		case c == '|':
			flush()
			if next, ok := peek(i); ok && next == '|' {
				tokens = append(tokens, Token{Kind: Or, Pos: i})
				i++
			} else {
				tokens = append(tokens, Token{Kind: Pipe})
			}
		case c == '&':
			flush()
			if next, ok := peek(i); ok && next == '&' {
				tokens = append(tokens, Token{Kind: And, Pos: i})
				i++
				continue
			}
			// 裸 & 是后台执行，不是文件名的一部分；当成词就是在悄悄改语义。
			return nil, errBackground
		case c == ';':
			flush()
			tokens = append(tokens, Token{Kind: Semi, Pos: i})
		// $ 只有后面跟展开起始符时才是特殊字符（$(, ${, $NAME…）；
		// $ 后面是 / 或空格时 bash 也当字面量，这里照做。
		case c == '$' && i+1 < len(rs) && isExpansionStart(rs[i+1]):
			return nil, errFreeShell
		case c == '`':
			return nil, errFreeShell
		default:
			inWord = true
			word.WriteRune(c)
		}
	}
	flush()
	return tokens, nil
}

// isExpansionStart 判断 bash 里 $ 后面跟哪些字符才算展开起始
// （$(, ${, $NAME, $?, $#…）。s/$/x/ 的 $、行尾的 $ 在 bash 里是字面量。
func isExpansionStart(ch rune) bool {
	if ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
		return true
	}
	return strings.ContainsRune("(_{#?@*!$-)", ch)
}

// Words 返回全部词（供只关心词的调用方使用；遇到重定向/管道返回 false）。
func Words(tokens []Token) ([]string, bool) {
	words := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if t.Kind != Word {
			return nil, false
		}
		words = append(words, t.Text)
	}
	return words, true
}
