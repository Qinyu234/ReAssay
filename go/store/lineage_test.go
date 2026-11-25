package store

import "testing"

func metaRow(t *testing.T, st *Store, id string) (string, string, int, string) {
	t.Helper()
	var parent, root, kind string
	var depth int
	if err := st.db.QueryRow(st.q("select parent, root, depth, kind from session_meta where session_id = ?"),
		id).Scan(&parent, &root, &depth, &kind); err != nil {
		t.Fatalf("read session_meta for %s: %v", id, err)
	}
	return parent, root, depth, kind
}

type assertLineageArgs struct {
	t      *testing.T
	header Header
	parent string
	root   string
	depth  int
	kind   string
}

func assertLineage(args assertLineageArgs) {
	__ractx := &_ra641ac68Ctx{v0: args.t, v1: args.header, v2: args.parent, v3: args.root, v4: args.depth, v5: args.kind}
	defer func() {
		value := recover()
		_ra641ac68RecoverReturn(value)
	}()
	defer func() {
		_ra641ac68RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra641ac68Ctx struct {
	v0     *testing.T
	v1     Header
	v2     string
	v3     string
	v4     int
	v5     string
	defers []func()
}

func (__ractx *_ra641ac68Ctx) _ra641ac68Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra641ac68Ctx) _ra641ac68Cond3() bool {
	return _raAny(func() bool {
		return __ractx.v1.Parent != __ractx.v2
	}, func() bool {
		return __ractx.v1.Root !=
			__ractx.v3
	}, func() bool {
		return __ractx.v1.Depth != __ractx.v4
	}, func() bool {
		return __ractx.v1.Kind != __ractx.v5
	})
}
func (__ractx *_ra641ac68Ctx) _ra641ac68Step5() {
	__ractx.v0.Fatalf("lineage = parent %q root %q depth %d kind %q，want %q %q %d %q",
		__ractx.v1.Parent, __ractx.v1.Root, __ractx.v1.Depth, __ractx.v1.Kind, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5)
}
func (__ractx *_ra641ac68Ctx) _ra641ac68Then4() {
	__ractx._ra641ac68Step5()
}
func (__ractx *_ra641ac68Ctx) _ra641ac68If2() {
	if __ractx._ra641ac68Cond3() {
		__ractx._ra641ac68Then4()
	}
}
func (__ractx *_ra641ac68Ctx) execute() {
	__ractx._ra641ac68Step1()
	__ractx._ra641ac68If2()
}

var _ra641ac68Return = &struct{}{}

type _ra641ac68Loop struct {
	id        int
	breakLoop bool
}

func _ra641ac68RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra641ac68RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra641ac68Return {
		panic(value)
	}
}
func _ra641ac68RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra641ac68RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra641ac68RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra641ac68Loop)
	if !_ra641ac68LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra641ac68LoopMatches(signal _ra641ac68Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
