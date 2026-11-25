package bash

func _ra5f7330eeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5f7330eeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5f7330eeReturn {
		panic(value)
	}
}
func _ra5f7330eeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5f7330eeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5f7330eeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5f7330eeLoop)
	if !_ra5f7330eeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5f7330eeLoopMatches(signal _ra5f7330eeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5f7330eeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5f7330eeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
func (p *parser) parseList(depth int, close Kind, current *scope, segStart int) (result1 []Atom, result2 error) {
	__ractx := &_ra86432df9Ctx{v0: p, v1: depth, v2: close, v3: current, v4: segStart}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra86432df9RecoverReturn(value)
	}()
	defer func() {
		_ra86432df9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
