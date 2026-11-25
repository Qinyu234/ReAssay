package commentlint

import (
	"strings"
	"testing"
)

func _ra250ca643RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra250ca643Loop)
	if !_ra250ca643LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra250ca643LoopMatches(signal _ra250ca643Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra250ca643All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra250ca643Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestScanSortedAndDeterministic(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "b.js", "// b\n")
	writeFile(t, root, "a.js", "// a\n")
	writeFile(t, root, "sub/c.js", "// c\n")
	got, err := Scan(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	want := []Finding{{Path: "a.js", Line: 1, Column: 1,
		Text: "// a"}, {Path: "b.js", Line: 1, Column: 1, Text: "// b"}, {Path: "sub/c.js", Line: 1, Column: 1, Text: "// c"}}
	assertFindings(t, got, want)
}
func TestScanTrimsAndCapsText(t *testing.T) {
	__ractx := &_ra57379071Ctx{v0: t}
	defer func() {
		value := recover()
		_ra57379071RecoverReturn(value)
	}()
	defer func() {
		_ra57379071RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra57379071Ctx struct {
	v0     *testing.T
	v1     string
	v2     []Finding
	v3     error
	defers []func()
}

func (__ractx *_ra57379071Ctx) _ra57379071Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra57379071Ctx) _ra57379071Step2() {
	writeFile(__ractx.v0, __ractx.v1, "long.js", "// "+strings.Repeat("x", 300)+"\n")
}
func (__ractx *_ra57379071Ctx) _ra57379071Step3() {
	__ractx.v2, __ractx.v3 = Scan(__ractx.v1)
}
func (__ractx *_ra57379071Ctx) _ra57379071Cond5() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra57379071Ctx) _ra57379071Step7() {
	__ractx.v0.Fatalf("scan: %v", __ractx.v3)
}
func (__ractx *_ra57379071Ctx) _ra57379071Then6() {
	__ractx._ra57379071Step7()
}
func (__ractx *_ra57379071Ctx) _ra57379071If4() {
	if __ractx._ra57379071Cond5() {
		__ractx._ra57379071Then6()
	}
}
func (__ractx *_ra57379071Ctx) _ra57379071Cond9() bool {
	return len(__ractx.v2) != 1
}
func (__ractx *_ra57379071Ctx) _ra57379071Step11() {
	__ractx.v0.Fatalf("want one finding: %#v", __ractx.v2)
}
