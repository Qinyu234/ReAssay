package configuration

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func validateComponents(components []Component) (result1 error) {
	__ractx := &_raff476246Ctx{v0: components}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raff476246RecoverReturn(value)
	}()
	defer func() {
		_raff476246RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raff476246Ctx struct {
	v0     []Component
	t1     error
	v2     int
	v3     Component
	v4     string
	defers []func()
	t6     []Component
	t7     string
}

func (__ractx *_raff476246Ctx) _raff476246RangeValue2() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_raff476246Ctx) _raff476246Step4() {
	__ractx.v4 = fmt.Sprintf("components[%d]", __ractx.v2)
}
func (__ractx *_raff476246Ctx) _raff476246Case6() bool {
	return _raff476246Any(func() bool {
		return __ractx.t7 == "mcp"
	}, func() bool {
		return __ractx.t7 == "skill"
	}, func() bool {
		return __ractx.t7 == "tool"
	}, func() bool {
		return __ractx.t7 == "persona"
	})
}
func (__ractx *_raff476246Ctx) _raff476246CaseBody7() {
}
func (__ractx *_raff476246Ctx) _raff476246SwitchDefault8() {
	{
		__ractx.t1 = &ValidationError{Field: __ractx.v4 + ".kind", Reason: fmt.Sprintf("unknown kind %q", __ractx.v3.Kind)}
		panic(_raff476246Return)
	}
}
func (__ractx *_raff476246Ctx) _raff476246Case9() {
	if __ractx._raff476246Case6() {
		__ractx._raff476246CaseBody7()
		return
	} else {
		__ractx._raff476246SwitchDefault8()
	}
}
func (__ractx *_raff476246Ctx) _raff476246Switch5() {
	__ractx.t7 = __ractx.v3.Kind
	__ractx._raff476246Case9()
}
func (__ractx *_raff476246Ctx) _raff476246Cond11() bool {
	return strings.TrimSpace(__ractx.v3.ID) == ""
}
func (__ractx *_raff476246Ctx) _raff476246Then12() {
	{
		__ractx.t1 = &ValidationError{Field: __ractx.v4 + ".id", Reason: "must not be empty"}
		panic(_raff476246Return)
	}
}
func (__ractx *_raff476246Ctx) _raff476246If10() {
	if __ractx._raff476246Cond11() {
		__ractx._raff476246Then12()
	}
}
func (__ractx *_raff476246Ctx) _raff476246Cond14() bool {
	return utf8.RuneCountInString(__ractx.v3.ID) > 200
}
func (__ractx *_raff476246Ctx) _raff476246Then15() {
	{
		__ractx.t1 = &ValidationError{Field: __ractx.v4 + ".id", Reason: "must be at most 200 characters"}
		panic(_raff476246Return)
	}
}
func (__ractx *_raff476246Ctx) _raff476246If13() {
	if __ractx._raff476246Cond14() {
		__ractx._raff476246Then15()
	}
}
