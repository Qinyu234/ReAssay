package host

// 这条测的是两个切片的接缝：链记录里的 call（模型那次工具调用的 id）必须
// 原样出现在 /api/chain 的 JSON 里。host 直接序列化 world.Record，所以它不
// 应该有自己的拷贝——哪天 world 加字段而界面看不见，就是在这里断的。

import (
	"testing"

	"reassay/world"
)

// 带 call 的记录经 HTTP 往返之后，call 还在。
func TestChainCarriesCallID(t *testing.T) {
	server, _ := newTestServer(t)
	if _, err := server.k.Chain().AppendAtom("echo hi > a.txt", "call_seam", "g1", 1, nil); err != nil {
		t.Fatalf("追加链记录: %v", err)
	}

	rec := get(t, server.Handler(), "/api/chain")
	var page chainResponse
	decodeJSON(t, rec, &page)
	if len(page.Records) != 1 {
		t.Fatalf("记录数 = %d，想要 1", len(page.Records))
	}
	if got := page.Records[0].Call; got != "call_seam" {
		t.Fatalf("call = %q，想要 call_seam", got)
	}

	// 单条端点与列表必须一致，不能各查各的。
	single := get(t, server.Handler(), "/api/chain/1")
	var record world.Record
	decodeJSON(t, single, &record)
	if record.Call != page.Records[0].Call {
		t.Fatalf("单条 call = %q，列表 call = %q", record.Call, page.Records[0].Call)
	}
}
