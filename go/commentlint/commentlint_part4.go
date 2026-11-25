package commentlint

func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case52() bool {
	return __ractx.t16 == ".css"
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step54() {
	__ractx.v13 = scanCSS(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody53() {
	__ractx._rad19f4a51Step54()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case55() bool {
	return __ractx.t16 == ".html"
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step57() {
	__ractx.v13 = scanHTML(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody56() {
	__ractx._rad19f4a51Step57()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case58() bool {
	return __ractx.t16 == ".dfy"
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step60() {
	__ractx.v13 = scanDafny(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody59() {
	__ractx._rad19f4a51Step60()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case61() bool {
	return __ractx.t16 == ".ps1"
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step63() {
	__ractx.v13 = scanPowerShell(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody62() {
	__ractx._rad19f4a51Step63()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51SwitchEnd64() {
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case65() {
	if __ractx._rad19f4a51Case61() {
		__ractx._rad19f4a51CaseBody62()
		return
	} else {
		__ractx._rad19f4a51SwitchEnd64()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case66() {
	if __ractx._rad19f4a51Case58() {
		__ractx._rad19f4a51CaseBody59()
		return
	} else {
		__ractx._rad19f4a51Case65()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case67() {
	if __ractx._rad19f4a51Case55() {
		__ractx._rad19f4a51CaseBody56()
		return
	} else {
		__ractx._rad19f4a51Case66()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case68() {
	if __ractx._rad19f4a51Case52() {
		__ractx._rad19f4a51CaseBody53()
		return
	} else {
		__ractx._rad19f4a51Case67()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case69() {
	if __ractx._rad19f4a51Case49() {
		__ractx._rad19f4a51CaseBody50()
		return
	} else {
		__ractx._rad19f4a51Case68()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case70() {
	if __ractx._rad19f4a51Case46() {
		__ractx._rad19f4a51CaseBody47()
		return
	} else {
		__ractx._rad19f4a51Case69()
	}
}
