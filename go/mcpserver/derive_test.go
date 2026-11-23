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
		modelserver.ChatResponse{Text: "看过了。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)
	if response, raw := f.send(t, f.session.ID(), sendBody("先读 a.txt", 0)); response.StatusCode != 200 {
		t.Fatalf("send：%d %s", response.StatusCode, raw)
	}

	context := f.derive(t, 0)
	if strings.Contains(context.Text, "[已变]") {
		t.Fatalf("世界还没变就标了已变：\n%s", context.Text)
	}
	if !strings.Contains(context.Text, "先读 a.txt") {
		t.Fatalf("上下文里没有目标：\n%s", context.Text)
	}
	if len(context.Reads) != 1 || context.Reads[0].Stale {
		t.Fatalf("读条目 = %+v", context.Reads)
	}

	if err := os.WriteFile(filepath.Join(f.root, "a.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatalf("改文件：%v", err)
	}
	context = f.derive(t, 0)
	if len(context.Reads) != 1 || !context.Reads[0].Stale {
		t.Fatalf("世界变了，读条目没标已变：%+v", context.Reads)
	}
	if !strings.Contains(context.Text, "[已变]") {
		t.Fatalf("文字里没有 [已变]：\n%s", context.Text)
	}
}

func TestDeriveBudgetDropsReads(t *testing.T) {
	f := newFixture(t)
	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	for index := 0; index < 25; index++ {
		path := fmt.Sprintf("file-%02d.txt", index)
		if err := os.WriteFile(filepath.Join(f.root, path), []byte(strings.Repeat("x", 200)), 0o644); err != nil {
			t.Fatalf("造文件：%v", err)
		}
		event := store.Event{
			Type: "read", Dir: "out",
			Read: &store.ReadRef{Path: path, Via: "read"},
		}
		if err := session.Append(event); err != nil {
			t.Fatalf("写读记录：%v", err)
		}
	}
	context := f.derive(t, 900)
	if len(context.Text) > 900+100 {
		t.Fatalf("上下文 %d 字节，超过预算 900 太多", len(context.Text))
	}
	if context.DroppedReads == 0 && !context.Truncated {
		t.Fatalf("预算裁掉了东西却没报：dropped=%d truncated=%v", context.DroppedReads, context.Truncated)
	}
	if context.Budget != 900 {
		t.Fatalf("Budget = %d", context.Budget)
	}
}

func TestChainAppearsInContext(t *testing.T) {
	f := newFixture(t)
	chain, err := world.OpenChain(filepath.Join(f.root, world.StateDir))
	if err != nil {
		t.Fatalf("开链：%v", err)
	}
	pair := world.Pair{
		Forward: world.Op{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("two\n")},
		Inverse: world.Op{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("one\n")},
	}
	if _, err := chain.Append("echo two > a.txt", []world.Pair{pair}); err != nil {
		t.Fatalf("写链：%v", err)
	}

	context := f.derive(t, 0)
	if len(context.Changed) != 1 || context.Changed[0].Path != "a.txt" {
		t.Fatalf("改过 = %+v", context.Changed)
	}
	if context.Chain.Head != context.Changed[0].Seq {
		t.Fatalf("链头 %d 与改动序号 %d 不一致", context.Chain.Head, context.Changed[0].Seq)
	}
	if !strings.Contains(context.Text, "链 #1") {
		t.Fatalf("文字里没有链号：\n%s", context.Text)
	}
}
