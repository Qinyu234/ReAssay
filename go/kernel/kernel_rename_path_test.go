package kernel

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRenameFileRejectsMissingSource(t *testing.T) {
	k := openK(t)
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "missing.txt", "b.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a missing source should return ErrNotExist, got %v", err)
	}
}
func TestRenameFileRejectsMissingParent(t *testing.T) {
	k := openK(t)
	if err := os.WriteFile(filepath.Join(k.World().Root(), "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "dir/b.txt"); !errors.Is(err, ErrNoParent) {
		t.Fatalf("a missing parent should return ErrNoParent, got %v", err)
	}
}
func TestRenameFileRejectsFileAsParent(t *testing.T) {
	__ractx := &_ra4b0c4df7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra4b0c4df7RecoverReturn(value)
	}()
	defer func() {
		_ra4b0c4df7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4b0c4df7Ctx struct {
	v0     *testing.T
	v1     *K
	v2     string
	v3     error
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Step1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2 = __ractx.v1.World().Root()
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7IfInit4() {
	__ractx.v3 = os.WriteFile(filepath.Join(__ractx.v2, "a.txt"), []byte("hello"), 0o644)
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Then5() {
	__ractx._ra4b0c4df7Step6()
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7If2() {
	__ractx._ra4b0c4df7IfInit4()
	if __ractx._ra4b0c4df7Cond3() {
		__ractx._ra4b0c4df7Then5()
	}
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7IfInit9() {
	__ractx.v4 = os.WriteFile(filepath.Join(__ractx.v2, "blocker.txt"), []byte("x"), 0o644)
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Then10() {
	__ractx._ra4b0c4df7Step11()
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7If7() {
	__ractx._ra4b0c4df7IfInit9()
	if __ractx._ra4b0c4df7Cond8() {
		__ractx._ra4b0c4df7Then10()
	}
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Cond13() bool {
	return !errors.Is(__ractx.v5, ErrNoParent)
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7IfInit14() {
	_, __ractx.v5 = __ractx.v1.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "blocker.txt/deep/b.txt")
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Step16() {
	__ractx.v0.Fatalf("a parent path that is not a directory should return ErrNoParent, got %v", __ractx.v5)
}
func (__ractx *_ra4b0c4df7Ctx) _ra4b0c4df7Then15() {
	__ractx._ra4b0c4df7Step16()
}
