package filesystem

import "testing"

func _ra9de7804eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9de7804eLoop)
	if !_ra9de7804eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9de7804eLoopMatches(signal _ra9de7804eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9de7804eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9de7804eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSedAddresses(t *testing.T) {
	cases := []struct {
		script string
		want   string
	}{{"sed -i 2d a.txt", "a\nc\n"}, {"sed -i 2c X a.txt",
		"a\nX\nc\n"}, {"sed -i 2a N a.txt", "a\nb\nN\nc\n"},
		{"sed -i 1i N a.txt", "N\na\nb\nc\n"}, {"sed -i 2,3c X a.txt",
			"a\nX\n"}, {"sed -i 9d a.txt", "a\nb\nc\n"}, {"sed -i 2s/b/B/ a.txt",
			"a\nB\nc\n"}, {"sed -i 2,3s/b/B/g a.txt", "a\nB\nc\n"}}
	for _, c := range cases {
		manager, w, _ := newManager(t, map[string]string{"a.txt": "a\nb\nc\n"})
		runScript(t, manager, c.script)
		if got := readFile(t, w, "a.txt"); got != c.want {
			t.Errorf("%s = %q, want %q", c.script, got, c.want)
		}
	}
}
func TestSedKeepsMissingTrailingNewline(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"a.txt": "a\nb"})
	runScript(t, manager, "sed -i s/a/A/ a.txt")
	if got := readFile(t, w, "a.txt"); got != "A\nb" {
		t.Fatalf("content = %q", got)
	}
}
func TestCatLsGrepHeadTailWc(t *testing.T) {
	__ractx := &_raf5dca181Ctx{v0: t}
	defer func() {
		value := recover()
		_raf5dca181RecoverReturn(value)
	}()
	defer func() {
		_raf5dca181RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf5dca181Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     string
	v3     string
	v4     string
	v5     string
	v6     string
	v7     string
	v8     string
	v9     string
	defers []func()
}

func (__ractx *_raf5dca181Ctx) _raf5dca181Step1() {
	__ractx.v1, _, _ = newManager(__ractx.v0,
		map[string]string{"a.txt": "one\ntwo\nthree\n", "d/b.txt": "two\n", "d/c.txt": "other\n"})
}
func (__ractx *_raf5dca181Ctx) _raf5dca181Cond3() bool {
	return __ractx.v2 != "one\ntwo\nthree\n"
}
func (__ractx *_raf5dca181Ctx) _raf5dca181IfInit4() {
	__ractx.v2 = runScript(__ractx.v0, __ractx.v1, "cat a.txt").Output
}
