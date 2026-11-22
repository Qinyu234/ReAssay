package bash

import (
	"errors"
	"testing"

	"reassay/world"
)

func TestTamperedErrorsCarrySentinel(t *testing.T) {
	before := world.StateFingerprint{Digest: "a"}
	after := world.StateFingerprint{Digest: "b"}

	if err := stateTamperedError(before, after); !errors.Is(err, ErrWorldMayBeDirty) {
		t.Errorf("指纹不对的错误没有带 ErrWorldMayBeDirty：%v", err)
	}
	if err := linkTamperedError([]string{"a/b"}); !errors.Is(err, ErrWorldMayBeDirty) {
		t.Errorf("新增链接的错误没有带 ErrWorldMayBeDirty：%v", err)
	}
}

func TestPreRunErrorsDoNotCarrySentinel(t *testing.T) {
	if errors.Is(errors.New("x"), ErrWorldMayBeDirty) {
		t.Fatal("普通错误不该匹配")
	}
}
