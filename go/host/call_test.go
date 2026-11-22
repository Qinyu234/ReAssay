package host

import (
	"testing"

	"reassay/world"
)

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

	single := get(t, server.Handler(), "/api/chain/1")
	var record world.Record
	decodeJSON(t, single, &record)
	if record.Call != page.Records[0].Call {
		t.Fatalf("单条 call = %q，列表 call = %q", record.Call, page.Records[0].Call)
	}
}
