package auth

import "testing"

type _ra19bd1c99Ctx struct {
	v0     *testing.T
	v1     Rights
	v2     Rights
	v3     Rights
	v4     error
	v5     error
	v6     error
	v7     Rights
	v8     Rights
	v9     Rights
	v10    error
	v11    error
	v12    error
	v13    Rights
	v14    Rights
	v15    Rights
	v16    error
	v17    Rights
	v18    Rights
	v19    error
	v20    error
	defers []func()
}

func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, Options{Read: []string{"**"},
		Write: []string{"**"}, Exec: []string{"go", "git", "rm"}, Net: true, MaxBytes: -1, MaxAtoms: -1})
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step2() {
	__ractx.v2 = mustAttenuate(__ractx.v0, __ractx.v1,
		mustGrant(__ractx.v0, Options{Read: []string{"src/**"},
			Write: []string{"src/**"}, Exec: []string{"go"}, Net: true, MaxBytes: 4096, MaxAtoms: 100}))
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step3() {
	__ractx.v3 = mustAttenuate(__ractx.v0, __ractx.v2,
		mustGrant(__ractx.v0, Options{Read: []string{"src/a/*.go"},
			Write: []string{"src/a/**"}, Exec: []string{"go"}, Net: false, MaxBytes: 64, MaxAtoms: 1}))
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit6() {
	__ractx.v4 = __ractx.v2.Within(__ractx.v1)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step8() {
	__ractx.v0.Fatalf("session ⊆ user: %v", __ractx.v4)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then7() {
	__ractx._ra19bd1c99Step8()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If4() {
	__ractx._ra19bd1c99IfInit6()
	if __ractx._ra19bd1c99Cond5() {
		__ractx._ra19bd1c99Then7()
	}
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99IfInit11() {
	__ractx.v5 = __ractx.v3.Within(__ractx.v2)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Step13() {
	__ractx.v0.Fatalf("atom ⊆ session: %v", __ractx.v5)
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99Then12() {
	__ractx._ra19bd1c99Step13()
}
func (__ractx *_ra19bd1c99Ctx) _ra19bd1c99If9() {
	__ractx._ra19bd1c99IfInit11()
	if __ractx._ra19bd1c99Cond10() {
		__ractx._ra19bd1c99Then12()
	}
}
