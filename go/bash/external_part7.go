package bash

import (
	"fmt"
	"strings"
)

func _ra59d10e7cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra59d10e7cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func linkTamperedError(added []string) error {
	var b strings.Builder
	b.WriteString("After the external program returned, new links (symlinks/dir" +
		"ectory junctions) were created in the world; this change was" + " not recorded in the command chain:\n")
	for index, path := range added {
		if index == 10 {
			fmt.Fprintf(&b, "  ... (and %d more)\n", len(added)-10)
			break
		}
		fmt.Fprintf(&b, "  %s\n", path)
	}
	b.WriteString("\nWhy this is dangerous: path resolution in the world relies " +
		"on \"the resolved path still being below the root\". A link ca" +
		"n make later open/read/write calls pass through the world ro" +
		"ot, so an inverse may land outside the world, making undo ir" +
		"reversible or even corrupting files on the host machine.\n")
	b.WriteString("\nRecovery: delete these links first (they never entered the " +
		"chain, so undo does not handle them), then check whether the" +
		" link targets were changed by the external program; if so, r" +
		"estore the target files from a backup taken before the link " + "was created, or from version control.")
	return fmt.Errorf("%w\n\n%s", ErrWorldMayBeDirty, b.String())
}
func externalArgs(tokens []Token) (result1 []string, result2 []string, result3 bool) {
	__ractx := &_ra8606c566Ctx{v0: tokens}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		result3 = __ractx.t3
		_ra8606c566RecoverReturn(value)
	}()
	defer func() {
		_ra8606c566RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8606c566Ctx struct {
	v0     []Token
	t1     []string
	t2     []string
	t3     bool
	v4     []string
	v5     error
	v6     int
	v7     []string
	defers []func()
}

func (__ractx *_ra8606c566Ctx) _ra8606c566Step1() {
	__ractx.v4, __ractx.v5 = words(__ractx.v0)
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Cond3() bool {
	return __ractx.v5 != nil || len(__ractx.v4) == 0
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Then4() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = nil, nil, false
		panic(_ra8606c566Return)
	}
}
func (__ractx *_ra8606c566Ctx) _ra8606c566If2() {
	if __ractx._ra8606c566Cond3() {
		__ractx._ra8606c566Then4()
	}
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Step5() {
	__ractx.v6 = 0
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Cond7() bool {
	return __ractx.v6 < len(__ractx.v4) && isAssignment(__ractx.v4[__ractx.v6])
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Step9() {
	__ractx.v6++
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Loop8() {
	__ractx._ra8606c566Step9()
}
func (__ractx *_ra8606c566Ctx) _ra8606c566For6() {
	for __ractx._ra8606c566Cond7() {
		if _ra8606c566RunLoop(1, func() {
			__ractx._ra8606c566Loop8()
		}) {
			return
		}
	}
}
