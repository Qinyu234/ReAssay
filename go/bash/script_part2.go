package bash

func (__ractx *_raa640cb14Ctx) execute() {
	__ractx._raa640cb14Switch1()
	{
		__ractx.t1 = ""
		panic(_raa640cb14Return)
	}
}

var _raa640cb14Return = &struct{}{}

type _raa640cb14Loop struct {
	id        int
	breakLoop bool
}

func _raa640cb14RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa640cb14RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa640cb14Return {
		panic(value)
	}
}
func _raa640cb14RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa640cb14RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa640cb14RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa640cb14Loop)
	if !_raa640cb14LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa640cb14LoopMatches(signal _raa640cb14Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa640cb14All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa640cb14Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type Atom struct {
	Line     string
	Text     string
	Op       Op
	Step     *step
	External []string
	Env      []string
	negate   bool
	enters   []*scope
	leave    *scope
	scope    *scope
	state    *scriptState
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
