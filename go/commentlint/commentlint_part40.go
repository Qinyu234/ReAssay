package commentlint

func _ra85159821RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85159821RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85159821Return {
		panic(value)
	}
}
func _ra85159821RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85159821RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85159821RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85159821Loop)
	if !_ra85159821LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85159821LoopMatches(signal _ra85159821Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra85159821All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra85159821Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func endsPowerShellToken(c byte) bool {
	switch c {
	case ' ', '\t', ';', '|', '&', '(', '{', ')', '}', ']', ',':
		return true
	}
	return false
}
func newFinding(path string, data []byte, start, end int) Finding {
	if end > len(data) {
		end = len(data)
	}
	line, column := lineColumn(data, start)
	return Finding{Path: path, Line: line, Column: column, Text: cleanText(string(data[start:end]))}
}
func lineColumn(data []byte, offset int) (result1 int, result2 int) {
	__ractx := &_raa4954ac7Ctx{v0: data, v1: offset}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raa4954ac7RecoverReturn(value)
	}()
	defer func() {
		_raa4954ac7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa4954ac7Ctx struct {
	v0     []byte
	v1     int
	t2     int
	t3     int
	v4     int
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_raa4954ac7Ctx) _raa4954ac7Step1() {
	__ractx.v4, __ractx.v5 = 1, 1
}
