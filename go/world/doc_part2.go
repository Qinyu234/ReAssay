package world

import "strings"

type _ra623b2239Loop struct {
	id        int
	breakLoop bool
}

func _ra623b2239RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra623b2239RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra623b2239Return {
		panic(value)
	}
}
func _ra623b2239RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra623b2239RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra623b2239RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra623b2239Loop)
	if !_ra623b2239LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra623b2239LoopMatches(signal _ra623b2239Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra623b2239All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra623b2239Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (d Doc) Render() []byte {
	if len(d.Lines) == 0 {
		return nil
	}
	out := strings.Join(d.Lines, "\n")
	if d.TrailingNewline {
		out += "\n"
	}
	return []byte(out)
}
func (d Doc) Count() uint64 {
	return uint64(len(d.Lines))
}
func (d Doc) Range(from, to uint64) ([]byte, error) {
	if err := d.check(from, to); err != nil {
		return nil, err
	}
	return []byte(strings.Join(d.Lines[from-1:to], "\n")), nil
}
func (d Doc) check(from, to uint64) (result1 error) {
	__ractx := &_ra903a9cbeCtx{v0: d, v1: from, v2: to}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra903a9cbeRecoverReturn(value)
	}()
	defer func() {
		_ra903a9cbeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra903a9cbeCtx struct {
	v0     Doc
	v1     uint64
	v2     uint64
	t3     error
	defers []func()
}

func (__ractx *_ra903a9cbeCtx) _ra903a9cbeCond2() bool {
	return _raAny(func() bool {
		return __ractx.v1 == 0
	}, func() bool {
		return __ractx.v2 < __ractx.v1
	}, func() bool {
		return __ractx.v2 > __ractx.v0.Count()
	})
}
