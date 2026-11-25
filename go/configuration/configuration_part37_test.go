package configuration_test

import (
	"fmt"
	"reassay/configuration"
	"testing"
)

func _ra9dc4ba1aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9dc4ba1aReturn {
		panic(value)
	}
}
func _ra9dc4ba1aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9dc4ba1aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9dc4ba1aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9dc4ba1aLoop)
	if !_ra9dc4ba1aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9dc4ba1aLoopMatches(signal _ra9dc4ba1aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9dc4ba1aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9dc4ba1aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func withRevisionIdentity(content configuration.Revision, revision, createdAt int64) configuration.Revision {
	content.Revision = revision
	content.CreatedAt = createdAt
	return content
}
func revisionWithInstructions(count int) configuration.Revision {
	instructions := make([]string, count)
	for i := range instructions {
		instructions[i] = fmt.Sprintf("instruction_%03d", i)
	}
	if count == 1 {
		instructions[0] = "   "
	}
	return configuration.Revision{Instructions: instructions}
}
func digestOfRevision(t *testing.T, content configuration.Revision) string {
	t.Helper()
	got, err := configuration.Digest(content)
	if err != nil {
		t.Fatalf("Digest: %v", err)
	}
	return got
}
func TestConfigurationDigestEqualContent(t *testing.T) {
	__ractx := &_rae4869d87Ctx{v0: t}
	defer func() {
		value := recover()
		_rae4869d87RecoverReturn(value)
	}()
	defer func() {
		_rae4869d87RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae4869d87Ctx struct {
	v0     *testing.T
	v1     string
	v2     string
	defers []func()
}

func (__ractx *_rae4869d87Ctx) _rae4869d87Step1() {
	__ractx.v1 = digestOfRevision(__ractx.v0, fullRevision())
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Step2() {
	__ractx.v2 = digestOfRevision(__ractx.v0, fullRevision())
}
func (__ractx *_rae4869d87Ctx) _rae4869d87Cond4() bool {
	return __ractx.v1 != __ractx.v2
}
