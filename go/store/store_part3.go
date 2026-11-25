package store

import "strings"

func (__ractx *_ra6b484f38Ctx) execute() {
	{
		__ractx.v2 = *new(strings.Builder)
	}
	__ractx._ra6b484f38Range1()
	{
		__ractx.t1 = __ractx.v2.String()
		panic(_ra6b484f38Return)
	}
}

var _ra6b484f38Return = &struct{}{}

type _ra6b484f38Loop struct {
	id        int
	breakLoop bool
}

func _ra6b484f38RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6b484f38RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6b484f38Return {
		panic(value)
	}
}
func _ra6b484f38RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6b484f38RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6b484f38RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6b484f38Loop)
	if !_ra6b484f38LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6b484f38LoopMatches(signal _ra6b484f38Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6b484f38All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6b484f38Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type Header struct {
	Type      string `json:"type"`
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
	Parent    string `json:"parent"`
	Root      string `json:"root"`
	Depth     int    `json:"depth"`
	Kind      string `json:"kind"`
}
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
type AtomRef struct {
	Stage   int   `json:"stage"`
	Seq     int64 `json:"seq,omitempty"`
	Exit    int   `json:"exit"`
	Skipped bool  `json:"skipped,omitempty"`
}
type Session struct {
	Header Header
	Events []Event
	store  *Store
}
