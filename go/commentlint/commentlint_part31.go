package commentlint

func scanPowerShell(path string, data []byte) []Finding {
	findings, openQuote := scanPowerShellLines(path, data, true)
	if openQuote {
		findings, _ = scanPowerShellLines(path, data, false)
	}
	return findings
}
func scanPowerShellLines(path string, data []byte, multiline bool) (result1 []Finding, result2 bool) {
	__ractx := &_ra1ab69217Ctx{v0: path, v1: data, v2: multiline}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra1ab69217RecoverReturn(value)
	}()
	defer func() {
		_ra1ab69217RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1ab69217Ctx struct {
	v0     string
	v1     []byte
	v2     bool
	t3     []Finding
	t4     bool
	v5     []Finding
	v6     int
	v7     int
	v8     bool
	v9     int
	v10    string
	v11    byte
	v12    bool
	v13    int
	v14    int
	v15    string
	v16    int
	v17    int
	v18    int
	v19    bool
	v20    int
	v21    int
	v22    int
	v23    int
	v24    int
	v25    bool
	defers []func()
	t27    byte
}

func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step1() {
	__ractx.v5 = make([]Finding, 0)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step2() {
	__ractx.v6 = 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step3() {
	__ractx.v7 = 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step4() {
	__ractx.v8 = false
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step5() {
	__ractx.v9 = 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step6() {
	__ractx.v10 = ""
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step7() {
	__ractx.v12 = true
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond9() bool {
	return __ractx.v6 <= len(__ractx.v1)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step11() {
	__ractx.v13 = __ractx.v6
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond13() bool {
	return __ractx.v13 < len(__ractx.v1) && __ractx.v1[__ractx.v13] != '\n'
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step15() {
	__ractx.v13++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Loop14() {
	__ractx._ra1ab69217Step15()
}
