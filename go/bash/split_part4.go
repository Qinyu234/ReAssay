package bash

import (
	"errors"
	"strings"
)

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

func Split(line string) (result1 []Token, result2 error) {
	__ractx := &_ra4317608bCtx{v0: line}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra4317608bRecoverReturn(value)
	}()
	defer func() {
		_ra4317608bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4317608bCtx struct {
	v0     string
	t1     []Token
	t2     error
	v3     []Token
	v4     strings.Builder
	v5     bool
	v6     int
	v7     bool
	v8     []rune
	v9     func(end int)
	v10    func(at int)
	v11    func(i int) (rune, bool)
	v12    func(i int) bool
	v13    int
	v14    rune
	v15    rune
	v16    bool
	v17    rune
	v18    bool
	v19    rune
	v20    bool
	defers []func()
	t22    rune
}

func (__ractx *_ra4317608bCtx) _ra4317608bStep1() {
	__ractx.v5 = false
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep2() {
	__ractx.v6 = 0
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep3() {
	__ractx.v7 = true
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep4() {
	__ractx.v8 = []rune(__ractx.v0)
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep5() {
	__ractx.v9 = func(end int) {
		if !__ractx.v5 {
			return
		}
		__ractx.v3 = append(__ractx.v3, Token{Kind: Word, Text: __ractx.v4.String(), Pos: __ractx.v6, End: end})
		__ractx.v4.Reset()
		__ractx.v5 = false
		__ractx.v7 = false
	}
}
func (__ractx *_ra4317608bCtx) _ra4317608bStep6() {
	__ractx.v10 = func(at int) {
		if !__ractx.v5 {
			__ractx.v5 = true
			__ractx.v6 = at
		}
	}
}
