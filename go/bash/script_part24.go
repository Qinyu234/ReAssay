package bash

import "fmt"

func _raf8b42cfaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf8b42cfaReturn {
		panic(value)
	}
}
func _raf8b42cfaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf8b42cfaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf8b42cfaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf8b42cfaLoop)
	if !_raf8b42cfaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf8b42cfaLoopMatches(signal _raf8b42cfaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf8b42cfaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf8b42cfaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
