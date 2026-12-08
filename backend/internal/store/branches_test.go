package store

import (
	"context"
	"strings"
	"testing"
)

func TestLoadBranchesRejectsEmptyWpID(t *testing.T) {
	_, err := LoadBranches(context.Background(), &fakeEngine{}, "")
	if err == nil || !strings.Contains(err.Error(), "wp_id") {
		t.Fatalf("err = %v", err)
	}
}
