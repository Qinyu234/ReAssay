package store

import "time"

func _rac0b3c3c3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac0b3c3c3Return {
		panic(value)
	}
}
func _rac0b3c3c3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac0b3c3c3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac0b3c3c3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac0b3c3c3Loop)
	if !_rac0b3c3c3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac0b3c3c3LoopMatches(signal _rac0b3c3c3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac0b3c3c3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac0b3c3c3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Session) LastFsSeq() int64 {
	var max int64
	for _, ev := range s.Events {
		if ev.FsSeq > max {
			max = ev.FsSeq
		}
	}
	return max
}
func (s *Session) LastTodo() ([]TodoItem, bool) {
	for index := len(s.Events) - 1; index >= 0; index-- {
		if s.Events[index].Type == "todo" {
			return s.Events[index].Items, true
		}
	}
	return nil, false
}

type Summary struct {
	Session  string
	Provider string
	Model    string
	Cwd      string
	Turns    int
	Input    int
	Cached   int
	Output   int
	TTFTMs   int
	Ms       int
	Last     time.Time
}

func Summarize(session *Session) (result1 Summary) {
	__ractx := &_ra43e7e2daCtx{v0: session}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra43e7e2daRecoverReturn(value)
	}()
	defer func() {
		_ra43e7e2daRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra43e7e2daCtx struct {
	v0     *Session
	t1     Summary
	v2     Summary
	v3     Event
	defers []func()
	t5     []Event
}
