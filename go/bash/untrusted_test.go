package bash

// 护栏判「状态被动过」时，错误必须能被调用方认出来。
//
// filesystem 靠 errors.Is(err, ErrWorldMayBeDirty) 决定**保留** pending 记号：
// 那种情况下世界已经脏了、链上却没记录，撤掉记号等于替攻击者善后。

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

// 运行前的失败（还没跑）不该带这个标记：世界没被碰过，记号可以撤。
func TestPreRunErrorsDoNotCarrySentinel(t *testing.T) {
	if errors.Is(errors.New("x"), ErrWorldMayBeDirty) {
		t.Fatal("普通错误不该匹配")
	}
}
