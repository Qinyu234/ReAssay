package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra285c1380RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra285c1380Loop)
	if !_ra285c1380LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra285c1380LoopMatches(signal _ra285c1380Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra285c1380All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra285c1380Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExternalProgramFailureStillRecords(t *testing.T) {
	__ractx := &_rada4371d6Ctx{v0: t}
	defer func() {
		value := recover()
		_rada4371d6RecoverReturn(value)
	}()
	defer func() {
		_rada4371d6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rada4371d6Ctx struct {
	v0     *testing.T
	v1     string
	v2     *Manager
	v3     *world.World
	v4     *world.Chain
	v5     *world.Snapshot
	v6     error
	v7     Reply
	v8     []world.Record
	v9     error
	v10    error
	defers []func()
}

func (__ractx *_rada4371d6Ctx) _rada4371d6Step1() {
	__ractx.v1 = "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tos.Wri" +
		"teFile(\"out.txt\", []byte(\"half\"), 0o644)\n\tfmt.Println(\"wrote" + " out.txt\")\n\tos.Exit(3)\n}\n"

}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step2() {
	__ractx.v2, __ractx.v3, __ractx.v4 = newManager(__ractx.v0, map[string]string{"fail.go": __ractx.v1})
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step3() {
	__ractx.v5, __ractx.v6 = __ractx.v3.Capture()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Cond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step7() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then6() {
	__ractx._rada4371d6Step7()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If4() {
	if __ractx._rada4371d6Cond5() {
		__ractx._rada4371d6Then6()
	}
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step8() {
	__ractx.v7 = __ractx.v2.Run(context.Background(), "go run fail.go", "call-go")
}
