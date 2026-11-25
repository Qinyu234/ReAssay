package agent

import "fmt"

func (__ractx *_raaa421d51Ctx) _raaa421d51Then16() {
	{
		__ractx.t3 = badArguments(__ractx.v2, __ractx.v10)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51If14() {
	if __ractx._raaa421d51Cond15() {
		__ractx._raaa421d51Then16()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51CaseBody12() {
	__ractx._raaa421d51Step13()
	__ractx._raaa421d51If14()
	{
		__ractx.t3 = __ractx.v1.Write(__ractx.v0, __ractx.v2.ID, __ractx.v8, __ractx.v9)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case17() bool {
	return __ractx.t18 == "edit"
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Step19() {
	__ractx.v11, __ractx.v12, __ractx.v13, __ractx.v14 = parseEdit(__ractx.v2.Arguments)
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Cond21() bool {
	return __ractx.v14 != nil
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Then22() {
	{
		__ractx.t3 = badArguments(__ractx.v2, __ractx.v14)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51If20() {
	if __ractx._raaa421d51Cond21() {
		__ractx._raaa421d51Then22()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51CaseBody18() {
	__ractx._raaa421d51Step19()
	__ractx._raaa421d51If20()
	{
		__ractx.t3 = __ractx.v1.Edit(__ractx.v0, __ractx.v2.ID, __ractx.v11, __ractx.v12, __ractx.v13)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case23() bool {
	return __ractx.t18 == "todo"
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Step25() {
	__ractx.v15, __ractx.v16 = parseTodo(__ractx.v2.Arguments)
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Cond27() bool {
	return __ractx.v16 != nil
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Then28() {
	{
		__ractx.t3 = badArguments(__ractx.v2, __ractx.v16)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51If26() {
	if __ractx._raaa421d51Cond27() {
		__ractx._raaa421d51Then28()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51CaseBody24() {
	__ractx._raaa421d51Step25()
	__ractx._raaa421d51If26()
	{
		__ractx.t3 = __ractx.v1.Todo(__ractx.v0, __ractx.v15)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51SwitchDefault29() {
	{
		__ractx.t3 = Result{Output: fmt.Sprintf("unknown tool: %s", __ractx.v2.Name), ExitCode: -1}
		panic(_raaa421d51Return)
	}
}
