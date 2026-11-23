package bash

import (
	"fmt"
	"strings"
)

const maxNesting = 8

type Op int

const (
	OpStart Op = iota
	OpSeq
	OpAnd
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

type Atom struct {
	Line     string
	Text     string
	Op       Op
	Step     *step
	External []string
	Env      []string

	negate bool
	enters []*scope
	leave  *scope
	scope  *scope
	state  *scriptState
}

type scope struct {
	parent   *scope
	base     string
	entered  bool
	negate   bool
	subshell bool
	lastExit int
	lastErr  error
}

type scriptState struct {
	lastExit int
	lastErr  error
}

func (a Atom) Write() bool {
	if a.External != nil {
		if len(a.External) == 0 {
			return true
		}
		return !externalReadOnly(a.External[0], a.External)
	}
	if a.Step == nil {
		return false
	}
	return a.Step.write()
}

type Script struct {
	Atoms []Atom
}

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

type ScriptError struct {
	Line   string
	Reason string
}

func (e *ScriptError) Error() string {
	return e.Line + ": " + e.Reason
}

type parser struct {
	line   string
	runes  []rune
	tokens []Token
	index  int
	state  *scriptState
}

func cutLine(line string, tokens []Token, state *scriptState) ([]Atom, error) {
	p := &parser{line: line, runes: []rune(line), tokens: tokens, state: state}
	return p.parseList(0, 0, nil, 0)
}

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
				return atoms, nil
			}
			return nil, fmt.Errorf("%s needs a command after it", nextOp)
		}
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

func breaksSegment(kind Kind) bool {
	switch kind {
	case Semi, And, Or, LParen, RParen, LBrace, RBrace:
		return true
	}
	return false
}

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
