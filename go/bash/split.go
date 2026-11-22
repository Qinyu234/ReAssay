package bash

import (
	"errors"
	"fmt"
	"strings"
)

func rejectFD(tokens []Token) error {
	for index, token := range tokens {
		if token.Kind != Redirect && token.Kind != RedirectAppend {
			continue
		}
		if index == 0 {
			continue
		}
		prev := tokens[index-1]
		if prev.Kind == Word && prev.End == token.Pos && isAllDigits(prev.Text) {
			return fmt.Errorf("fd redirect %s> is not supported; only stdout redirection is intercepted", prev.Text)
		}
	}
	return nil
}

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

type Kind int

const (
	Word Kind = iota
	Redirect
	RedirectAppend
	Pipe
	And
	Or
	Semi
	LParen
	RParen
	LBrace
	RBrace
	Bang
)

type Token struct {
	Kind Kind
	Text string
	Pos  int
	End  int
}

var (
	errSingle     = errors.New("unbalanced single quote")
	errDouble     = errors.New("unbalanced double quote")
	errBackslash  = errors.New("trailing backslash")
	errFreeShell  = errors.New("free-shell construct rejected; intercepted bash only")
	errBackground = errors.New("background & is not supported; write `a && b` or two lines")
)

func Split(line string) ([]Token, error) {
	var tokens []Token
	var word strings.Builder
	inWord := false
	wordStart := 0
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
			return nil, errBackground
		case c == ';':
			flush(i)
			tokens = append(tokens, Token{Kind: Semi, Pos: i})
			head = true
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

func boundary(ch rune) bool {
	return strings.ContainsRune(" \t;|&(){}!", ch)
}

func isExpansionStart(ch rune) bool {
	if ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
		return true
	}
	return strings.ContainsRune("(_{#?@*!$-)", ch)
}
