package bash

import (
	"errors"
	"testing"
)

func _ra7e6e3c0eLoopMatches(signal _ra7e6e3c0eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7e6e3c0eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7e6e3c0eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestScriptErrorCarriesTheLine(t *testing.T) {
	_, err := ParseScript("echo hi\nnope x")
	var scriptErr *ScriptError
	if !errors.As(err, &scriptErr) {
		t.Fatalf("error = %v", err)
	}
	if scriptErr.Line != "nope x" {
		t.Fatalf("line = %q", scriptErr.Line)
	}
}
func TestExternalArgsReadsEnvPrefix(t *testing.T) {
	__ractx := &_rac0934763Ctx{v0: t}
	defer func() {
		value := recover()
		_rac0934763RecoverReturn(value)
	}()
	defer func() {
		_rac0934763RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac0934763Ctx struct {
	v0     *testing.T
	v1     []Token
	v2     error
	v3     []string
	v4     []string
	v5     bool
	v6     []string
	v7     []string
	v8     string
	v9     []Token
	v10    error
	v11    bool
	defers []func()
	t13    []string
}

func (__ractx *_rac0934763Ctx) _rac0934763Step1() {
	__ractx.v1, __ractx.v2 = Split(`GOCACHE=/tmp/c go vet ./...`)
}
func (__ractx *_rac0934763Ctx) _rac0934763Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rac0934763Ctx) _rac0934763Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rac0934763Ctx) _rac0934763Then4() {
	__ractx._rac0934763Step5()
}
func (__ractx *_rac0934763Ctx) _rac0934763If2() {
	if __ractx._rac0934763Cond3() {
		__ractx._rac0934763Then4()
	}
}
func (__ractx *_rac0934763Ctx) _rac0934763Step6() {
	__ractx.v3, __ractx.v4, __ractx.v5 = externalArgs(__ractx.v1)
}
func (__ractx *_rac0934763Ctx) _rac0934763Cond8() bool {
	return !__ractx.v5
}
func (__ractx *_rac0934763Ctx) _rac0934763Step10() {
	__ractx.v0.Fatal("env prefix rejected")
}
func (__ractx *_rac0934763Ctx) _rac0934763Then9() {
	__ractx._rac0934763Step10()
}
func (__ractx *_rac0934763Ctx) _rac0934763If7() {
	if __ractx._rac0934763Cond8() {
		__ractx._rac0934763Then9()
	}
}
