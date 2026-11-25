package persona

func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If73() {
	__ractx._ra983c2bb6IfInit75()
	if __ractx._ra983c2bb6Cond74() {
		__ractx._ra983c2bb6Then76()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step78() {
	__ractx.v17, __ractx.v9 = __ractx.v1.Resolve("custom", 2, nil)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond80() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step82() {
	__ractx.v0.Fatalf("resolve the new revision: %v", __ractx.v9)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then81() {
	__ractx._ra983c2bb6Step82()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If79() {
	if __ractx._ra983c2bb6Cond80() {
		__ractx._ra983c2bb6Then81()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond84() bool {
	return __ractx.v17.Digest == __ractx.v8.Digest
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step86() {
	__ractx.v0.Fatal("the digest should change when the prompt changes")
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then85() {
	__ractx._ra983c2bb6Step86()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If83() {
	if __ractx._ra983c2bb6Cond84() {
		__ractx._ra983c2bb6Then85()
	}
}
func (__ractx *_ra983c2bb6Ctx) execute() {
	__ractx._ra983c2bb6Step1()
	__ractx._ra983c2bb6Step2()
	__ractx._ra983c2bb6Step3()
	__ractx._ra983c2bb6Step4()
	__ractx._ra983c2bb6If5()
	__ractx._ra983c2bb6Step10()
	__ractx._ra983c2bb6Step11()
	__ractx._ra983c2bb6Step12()
	__ractx._ra983c2bb6If13()
	__ractx._ra983c2bb6Step18()
	__ractx._ra983c2bb6If19()
	__ractx._ra983c2bb6Step24()
	__ractx._ra983c2bb6If25()
	__ractx._ra983c2bb6If29()
	__ractx._ra983c2bb6If33()
	__ractx._ra983c2bb6If37()
	__ractx._ra983c2bb6Step41()
	__ractx._ra983c2bb6If42()
	__ractx._ra983c2bb6Range46()
	__ractx._ra983c2bb6If53()
	__ractx._ra983c2bb6If57()
	__ractx._ra983c2bb6Step62()
	__ractx._ra983c2bb6If63()
	__ractx._ra983c2bb6If67()
	__ractx._ra983c2bb6Step71()
	__ractx._ra983c2bb6Step72()
	__ractx._ra983c2bb6If73()
	__ractx._ra983c2bb6Step78()
	__ractx._ra983c2bb6If79()
	__ractx._ra983c2bb6If83()
}

var _ra983c2bb6Return = &struct{}{}

type _ra983c2bb6Loop struct {
	id        int
	breakLoop bool
}

func _ra983c2bb6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra983c2bb6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra983c2bb6Return {
		panic(value)
	}
}
