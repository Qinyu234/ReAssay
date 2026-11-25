package mcpserver_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

func TestDeriveMarksStaleAfterWorldChanges(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-read", Name: "read", Arguments: `{"path":"a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "checked it."},
	)
	f := newFixtureWith(t, withModel(fake), nil)
	if response, raw := f.send(t, f.session.ID(), sendBody("read a.txt first", 0)); response.StatusCode != 200 {
		t.Fatalf("send：%d %s", response.StatusCode, raw)
	}

	context := f.derive(t, 0)
	if strings.Contains(context.Text, "[stale]") {
		t.Fatalf("marked as changed before the world changed:\n%s", context.Text)
	}
	if !strings.Contains(context.Text, "read a.txt first") {
		t.Fatalf("the context has no goal:\n%s", context.Text)
	}
	if len(context.Reads) != 1 || context.Reads[0].Stale {
		t.Fatalf("read entries = %+v", context.Reads)
	}

	if err := os.WriteFile(filepath.Join(f.root, "a.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatalf("modify file: %v", err)
	}
	context = f.derive(t, 0)
	if len(context.Reads) != 1 || !context.Reads[0].Stale {
		t.Fatalf("the world changed but the read entry was not marked changed: %+v", context.Reads)
	}
	if !strings.Contains(context.Text, "[stale]") {
		t.Fatalf("text does not contain [stale]:\n%s", context.Text)
	}
}

func TestDeriveBudgetDropsReads(t *testing.T) {
	f := newFixture(t)
	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("reload session: %v", err)
	}
	for index := 0; index < 25; index++ {
		path := fmt.Sprintf("file-%02d.txt", index)
		if err := os.WriteFile(filepath.Join(f.root, path), []byte(strings.Repeat("x", 200)), 0o644); err != nil {
			t.Fatalf("create file: %v", err)
		}
		event := store.Event{
			Type: "read", Dir: "out",
			Read: &store.ReadRef{Path: path, Via: "read"},
		}
		if err := session.Append(event); err != nil {
			t.Fatalf("write read record: %v", err)
		}
	}
	context := f.derive(t, 900)
	if len(context.Text) > 900+100 {
		t.Fatalf("context is %d bytes, far above the 900-byte budget", len(context.Text))
	}
	if context.DroppedReads == 0 && !context.Truncated {
		t.Fatalf("the budget dropped content without reporting it: dropped=%d truncated=%v", context.DroppedReads, context.Truncated)
	}
	if context.Budget != 900 {
		t.Fatalf("Budget = %d", context.Budget)
	}
}

func TestChainAppearsInContext(t *testing.T) {
	f := newFixture(t)
	chain, err := world.OpenChain(filepath.Join(f.root, world.StateDir))
	if err != nil {
		t.Fatalf("open chain: %v", err)
	}
	pair := world.Pair{
		Forward: world.Op{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("two\n")},
		Inverse: world.Op{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("one\n")},
	}
	if _, err := chain.Append("echo two > a.txt", []world.Pair{pair}); err != nil {
		t.Fatalf("write chain: %v", err)
	}

	context := f.derive(t, 0)
	if len(context.Changed) != 1 || context.Changed[0].Path != "a.txt" {
		t.Fatalf("changed = %+v", context.Changed)
	}
	if context.Chain.Head != context.Changed[0].Seq {
		t.Fatalf("chain head %d does not match the change seq %d", context.Chain.Head, context.Changed[0].Seq)
	}
	if !strings.Contains(context.Text, "chain #1") {
		t.Fatalf("the text does not contain the chain id:\n%s", context.Text)
	}
}
