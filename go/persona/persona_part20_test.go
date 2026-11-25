package persona

import (
	"os"
	"path/filepath"
	"testing"
)

func _ra98387108RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra98387108RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra98387108RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra98387108Loop)
	if !_ra98387108LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra98387108LoopMatches(signal _ra98387108Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra98387108All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra98387108Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOpenRejectsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "personas.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("malformed JSON should report an error")
	}
}
func TestReloadSeesAnotherCatalogPublish(t *testing.T) {
	__ractx := &_ra65052e54Ctx{v0: t}
	defer func() {
		value := recover()
		_ra65052e54RecoverReturn(value)
	}()
	defer func() {
		_ra65052e54RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra65052e54Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     string
	v3     *Catalog
	v4     error
	v5     Persona
	v6     error
	v7     error
	v8     Persona
	defers []func()
}

func (__ractx *_ra65052e54Ctx) _ra65052e54Step1() {
	__ractx.v1, __ractx.v2 = openCatalog(__ractx.v0)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step2() {
	__ractx.v3, __ractx.v4 = Open(__ractx.v2)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step6() {
	__ractx.v0.Fatalf("second open: %v", __ractx.v4)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Then5() {
	__ractx._ra65052e54Step6()
}
func (__ractx *_ra65052e54Ctx) _ra65052e54If3() {
	if __ractx._ra65052e54Cond4() {
		__ractx._ra65052e54Then5()
	}
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step7() {
	__ractx.v5, __ractx.v4 = __ractx.v3.PublishPersona(Persona{ID: "fresh", Name: "new persona", Prompt: "new hint"}, 0)
}
