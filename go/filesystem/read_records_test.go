package filesystem

import (
	"reassay/world"
	"testing"
)

func chainLen(t *testing.T, chain *world.Chain) int {
	t.Helper()
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	return len(records)
}
func TestReadToolRecordsOneRead(t *testing.T) {
	__ractx := &_ra7140ef3eCtx{v0: t}
	defer func() {
		value := recover()
		_ra7140ef3eRecoverReturn(value)
	}()
	defer func() {
		_ra7140ef3eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7140ef3eCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     int
	v4     Reply
	v5     Read
	v6     int
	defers []func()
}

func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, map[string]string{"a.txt": "one\ntwo\n"})
	__ractx.v3 = chainLen(__ractx.v0, __ractx.v2)
	__ractx.v4 = __ractx.v1.Read("a.txt", 0, 0)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eCond3() bool {
	return __ractx.v4.Err != nil
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep5() {
	__ractx.v0.Fatalf("read: %v", __ractx.v4.Err)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eThen4() {
	__ractx._ra7140ef3eStep5()
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIf2() {
	if __ractx._ra7140ef3eCond3() {
		__ractx._ra7140ef3eThen4()
	}
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eCond7() bool {
	return len(__ractx.v4.Reads) != 1
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep9() {
	__ractx.v0.Fatalf("reads = %+v, want exactly one", __ractx.v4.Reads)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eThen8() {
	__ractx._ra7140ef3eStep9()
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIf6() {
	if __ractx._ra7140ef3eCond7() {
		__ractx._ra7140ef3eThen8()
	}
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep10() {
	__ractx.v5 = __ractx.v4.Reads[0]
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eCond12() bool {
	return __ractx.v5.Path != "a.txt" || __ractx.v5.Digest != world.DigestOf([]byte("one\ntwo\n"))
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep14() {
	__ractx.v0.Fatalf("read = %+v", __ractx.v5)
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eThen13() {
	__ractx._ra7140ef3eStep14()
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eIf11() {
	if __ractx._ra7140ef3eCond12() {
		__ractx._ra7140ef3eThen13()
	}
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eCond16() bool {
	return _raAny(func() bool {
		return __ractx.v5.Lines != 2
	}, func() bool {
		return __ractx.v5.Bytes != 8
	}, func() bool {
		return __ractx.v5.Offset != 1
	}, func() bool {
		return __ractx.v5.Limit != readDefaultLimit
	})
}
func (__ractx *_ra7140ef3eCtx) _ra7140ef3eStep18() {
	__ractx.v0.Fatalf("counts are wrong: %+v", __ractx.v5)
}
