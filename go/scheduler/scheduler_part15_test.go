package scheduler

import (
	"context"
	"strings"
	"testing"
)

func _ra703bb795RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra703bb795RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra703bb795RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra703bb795Loop)
	if !_ra703bb795LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra703bb795LoopMatches(signal _ra703bb795Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra703bb795All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra703bb795Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEngineCapsStringOutput(t *testing.T) {
	__ractx := &_ra2f76c9eCtx{v0: t}
	defer func() {
		value := recover()
		_ra2f76c9eRecoverReturn(value)
	}()
	defer func() {
		_ra2f76c9eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2f76c9eCtx struct {
	v0     *testing.T
	v1     []Outcome
	v2     string
	v3     bool
	v4     string
	defers []func()
}

func (__ractx *_ra2f76c9eCtx) _ra2f76c9eStep1() {
	__ractx.v1 = New(Limits{MaxParallel: 1,
		MaxOutputBytes: 5}).Run(context.Background(), []Task{{ID: "chatty", Run: func(context.Context) (any, error) {
		return "abcdefgh", nil
	}}})
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1[0].Value.(string)
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eCond4() bool {
	return !__ractx.v3
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eStep6() {
	__ractx.v0.Fatalf("value = %T, want string", __ractx.v1[0].Value)
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eThen5() {
	__ractx._ra2f76c9eStep6()
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eIf3() {
	if __ractx._ra2f76c9eCond4() {
		__ractx._ra2f76c9eThen5()
	}
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eStep7() {
	__ractx.v4 = strings.SplitN(__ractx.v2, "\n", 2)[0]
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eCond9() bool {
	return __ractx.v4 != "abcde" || !strings.Contains(__ractx.v2, "truncated")
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eStep11() {
	__ractx.v0.Fatalf("capped value = %q, want abcde plus a truncation note", __ractx.v2)
}
func (__ractx *_ra2f76c9eCtx) _ra2f76c9eThen10() {
	__ractx._ra2f76c9eStep11()
}
