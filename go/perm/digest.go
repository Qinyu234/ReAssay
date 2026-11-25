package perm

import (
	"crypto/sha256"
	"hash"
	"sort"
)

func (c Capability) Digest() (result1 string) {
	__ractx := &_ra17b01b00Ctx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra17b01b00RecoverReturn(value)
	}()
	defer func() {
		_ra17b01b00RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra17b01b00Ctx struct {
	v0 Capability
	t1 string
	v2 hash.Hash
	v3 []Kind
	v4 Kind
	v5 struct {
		label  string
		values []string
	}
	v6     []string
	v7     string
	defers []func()
	t9     []Kind
	t10    []struct {
		label  string
		values []string
	}
	t11 []string
}

func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step1() {
	__ractx.v2 = sha256.New()
	writeDigestString(__ractx.v2, "reassay/perm/capability/v1")
	writeDigestString(__ractx.v2, "scope.workspace")
	writeDigestString(__ractx.v2, __ractx.v0.scope.WorkspaceID)
	writeDigestString(__ractx.v2, "scope.path")
	writeDigestString(__ractx.v2, __ractx.v0.scope.PathPrefix)
	writeDigestString(__ractx.v2, "scope.session")
	writeDigestString(__ractx.v2, __ractx.v0.scope.SessionID)
	writeDigestString(__ractx.v2, "scope.configuration")
	writeDigestString(__ractx.v2, __ractx.v0.scope.ConfigurationID)
	__ractx.v3 = cloneKinds(__ractx.v0.kinds)
	sort.Slice(__ractx.v3, func(i, j int) bool {
		return __ractx.v3[i] < __ractx.v3[j]
	})
	writeDigestString(__ractx.v2, "kinds")
	writeDigestInt(__ractx.v2, int64(len(__ractx.v3)))
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00RangeValue3() {
	__ractx.t9 = __ractx.v3
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step5() {
	writeDigestString(__ractx.v2, string(__ractx.v4))
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Loop4() {
	__ractx._ra17b01b00Step5()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Range2() {
	__ractx._ra17b01b00RangeValue3()
	for _, __ractx.v4 = range __ractx.t9 {
		if _ra17b01b00RunLoop(1, func() {
			__ractx._ra17b01b00Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step6() {
	writeDigestString(__ractx.v2, "delegate")
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Cond8() bool {
	return __ractx.v0.delegate
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step10() {
	writeDigestInt(__ractx.v2, 1)
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Then9() {
	__ractx._ra17b01b00Step10()
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00If7() {
	if __ractx._ra17b01b00Cond8() {
		__ractx._ra17b01b00Then9()
		return
	} else {
		__ractx._ra17b01b00Else11()
	}
}
func (__ractx *_ra17b01b00Ctx) _ra17b01b00Step12() {
	writeDigestInt(__ractx.v2, 0)
}
