package world

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"testing"
)

func TestObjectStoreKeepsIncompressibleRaw(t *testing.T) {
	w := tempWorld(t)
	random := make([]byte, 4096)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string][]byte{"tiny": []byte("x"), "incompressible": random} {
		t.Run(name, func(t *testing.T) {
			digest, err := w.objects.put(raw)
			if err != nil {
				t.Fatal(err)
			}
			if want := digestOf(raw); digest != want {
				t.Fatalf("digest = %s, want the raw-byte digest %s", digest, want)
			}
			stored, err := os.ReadFile(w.objects.blobPath(digest))
			if err != nil {
				t.Fatal(err)
			}
			if hasZstdMagic(stored) {
				t.Fatal("payloads that do not compress well should not be stored as zstd frames")
			}
			if !bytes.Equal(stored, raw) {
				t.Fatalf("on-disk bytes are not the raw bytes: %d -> %d bytes", len(stored), len(raw))
			}
		})
	}
}
func TestObjectStoreMissingBlob(t *testing.T) {
	__ractx := &_rab7ca21feCtx{v0: t}
	defer func() {
		value := recover()
		_rab7ca21feRecoverReturn(value)
	}()
	defer func() {
		_rab7ca21feRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab7ca21feCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     []byte
	v4     bool
	v5     error
	v6     ErrNoBlob
	defers []func()
}

func (__ractx *_rab7ca21feCtx) _rab7ca21feStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feStep2() {
	__ractx.v2 = digestOf([]byte("never stored"))
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feStep3() {
	__ractx.v3, __ractx.v4, __ractx.v5 = __ractx.v1.objects.get(__ractx.v2)
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feCond5() bool {
	return !errors.As(__ractx.v5, &__ractx.v6)
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feStep7() {
	__ractx.v0.Fatalf("get = (%q, %v, %v), want ErrNoBlob", __ractx.v3, __ractx.v4, __ractx.v5)
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feThen6() {
	__ractx._rab7ca21feStep7()
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feIf4() {
	if __ractx._rab7ca21feCond5() {
		__ractx._rab7ca21feThen6()
	}
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feCond9() bool {
	return __ractx.v4 || __ractx.v3 != nil
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feStep11() {
	__ractx.v0.Fatalf("a missing blob should not be returned: %q", __ractx.v3)
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feThen10() {
	__ractx._rab7ca21feStep11()
}
func (__ractx *_rab7ca21feCtx) _rab7ca21feIf8() {
	if __ractx._rab7ca21feCond9() {
		__ractx._rab7ca21feThen10()
	}
}
