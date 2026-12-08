package store

import (
	"context"
	"strings"
	"testing"

	historypkg "github.com/reassay/reassay/internal/history"
)

func TestLoadTxLogRowsRejectsEmptyWpID(t *testing.T) {
	_, err := LoadTxLogRows(context.Background(), &fakeEngine{}, TxLogFilter{})
	if err == nil || !strings.Contains(err.Error(), "wp_id") {
		t.Fatalf("err = %v", err)
	}
}

func TestCountWriteSetEntries(t *testing.T) {
	n, err := countWriteSetEntries(`[{"os_path":"/a"}]`)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	n, err = countWriteSetEntries(`[]`)
	if err != nil || n != 0 {
		t.Fatalf("empty: n=%d err=%v", n, err)
	}
}

func TestQueryWireFromLoadedRows(t *testing.T) {
	rows := []historypkg.TxLogRow{
		{TxSeq: 1, BranchID: "main", HlcWallMs: 1, ChangedPathCount: 1},
	}
	limit := 10
	res, err := historypkg.QueryWire(rows, historypkg.WireQueryParams{WPID: "w", Limit: &limit})
	if err != nil || len(res.Items) != 1 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}
