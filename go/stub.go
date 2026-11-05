// 明确留空的接缝。**标注出来，而不是假装已实现。**
//
// 这两条在需求里是硬约束（H5 机密不可读、H6 内核不可改），当前版本没有实现，
// 也不打算用"看起来像做了"的方式占位：没有默认放行的开关，没有静默降级。
// `/v1/health` 会把它们列出来，调用方一眼能看到缺什么。
package main

import (
	"errors"
	"fmt"
)

// Stub 一条未实现的接缝。
type Stub struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Why    string `json:"why"`
}

// Stubs 是全部未实现项。**这里为空才是"都做了"。**
var Stubs = []Stub{
	{
		ID:     "H5",
		Name:   "secrets are unreadable",
		Status: "stub",
		Why:    "no secret band is configured and the read path has no denial range; tool return values are not checked before being recorded",
	},
	{
		ID:     "H6",
		Name:   "the kernel cannot be rewritten",
		Status: "stub",
		Why:    "default-deny, CAS and the append-only journal are implemented, but nothing proves there is no bypass path",
	},
}

// H5Redact 是机密带的接缝。它**拒绝**而不是原样返回：
// 一个永远放行的"脱敏"函数比没有更坏，因为调用方会以为自己安全。
func H5Redact(body []byte) ([]byte, error) {
	_ = body
	return nil, fmt.Errorf("%w: H5 secret band is a declared stub", ErrUnsupported)
}

// ErrStub 让调用方能判"这是留空，不是坏掉"。
var ErrStub = errors.New("declared_stub")
