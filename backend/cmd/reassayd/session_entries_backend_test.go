package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
)

func TestSessionCreateAppendsActivePointerAndReusesContext(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}

	created, err := sb.createSession(ctx, gateway.SessionCreateParams{
		WPID: "wp-s", BranchID: "main", PresetID: "preset-s", GrantID: "grant-s",
		ModelSpec: json.RawMessage(`{"provider":"ollama","endpoint_id":"e","model_id":"m"}`),
		ContextID: "ctx-s",
	})
	if err != nil {
		t.Fatalf("createSession: %v", err)
	}
	if created.ActiveContextID != "ctx-s" {
		t.Fatalf("active_context_id = %q, want ctx-s", created.ActiveContextID)
	}
	read, err := sb.ReadSession(ctx, gateway.SessionReadParams{SessionID: created.SessionID, Limit: intPtr(10)})
	if err != nil {
		t.Fatalf("ReadSession: %v", err)
	}
	if len(read.Items) != 1 || read.Items[0].Kind != "active" || read.Items[0].ContextID != "ctx-s" {
		t.Fatalf("initial entries = %+v", read.Items)
	}
}

func TestSessionAppendReadGrepGlobArchive(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	created, err := sb.createSession(ctx, gateway.SessionCreateParams{
		WPID: "wp-s", BranchID: "main", PresetID: "preset-s", GrantID: "grant-s",
		ModelSpec: json.RawMessage(`{"provider":"ollama"}`), ContextID: "ctx-s",
	})
	if err != nil {
		t.Fatal(err)
	}
	label := "needle-label"
	for i := 0; i < 3; i++ {
		app, err := sb.AppendSession(ctx, gateway.SessionAppendParams{
			SessionID: created.SessionID, ContextID: "ctx-s", Kind: "referenced", Label: &label,
			Provenance: json.RawMessage(`{"n":` + string(rune('0'+i)) + `}`),
		})
		if err != nil {
			t.Fatalf("AppendSession %d: %v", i, err)
		}
		if app.SessionSeq != int64(i+2) {
			t.Fatalf("session_seq = %d, want %d", app.SessionSeq, i+2)
		}
	}

	page1, err := sb.GrepSession(ctx, gateway.SessionGrepParams{
		SessionID: created.SessionID, Pattern: "needle", Limit: intPtr(1),
	})
	if err != nil {
		t.Fatalf("GrepSession: %v", err)
	}
	if len(page1.Items) != 1 || !page1.HasMore || page1.NextCursor == "" {
		t.Fatalf("grep page1 = %+v", page1)
	}
	page2, err := sb.GrepSession(ctx, gateway.SessionGrepParams{
		SessionID: created.SessionID, Pattern: "needle", Cursor: &page1.NextCursor, Limit: intPtr(1),
	})
	if err != nil {
		t.Fatalf("GrepSession page2: %v", err)
	}
	if len(page2.Items) != 1 || page2.Items[0].SessionSeq <= page1.Items[0].SessionSeq {
		t.Fatalf("grep page2 = %+v (page1 %+v)", page2, page1)
	}

	glob, err := sb.GlobSession(ctx, gateway.SessionGlobParams{
		SessionID: created.SessionID, Pattern: "needle-.*", Limit: intPtr(10),
	})
	if err != nil {
		t.Fatalf("GlobSession: %v", err)
	}
	if len(glob.Items) != 3 || glob.HasMore {
		t.Fatalf("glob = %+v", glob)
	}

	archived, err := sb.ArchiveSession(ctx, gateway.SessionArchiveParams{SessionID: created.SessionID})
	if err != nil {
		t.Fatalf("ArchiveSession: %v", err)
	}
	if archived.SessionSeq != 5 {
		t.Fatalf("archive seq = %d, want 5", archived.SessionSeq)
	}
	if _, err := sb.AppendSession(ctx, gateway.SessionAppendParams{
		SessionID: created.SessionID, ContextID: "ctx-s", Kind: "referenced",
	}); gateway.ErrCodeOf(err) != gateway.ErrSessionArchived {
		t.Fatalf("append after archive code = %q, want ErrSessionArchived", gateway.ErrCodeOf(err))
	}
	read, err := sb.ReadSession(ctx, gateway.SessionReadParams{SessionID: created.SessionID, Limit: intPtr(10)})
	if err != nil {
		t.Fatalf("ReadSession archived: %v", err)
	}
	if len(read.Items) != 5 || read.Items[4].Kind != "archived" {
		t.Fatalf("archived entries = %+v", read.Items)
	}
}

func TestContextCreateArchiveAndArchivedReadGrep(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	created, err := sb.CreateContext(ctx, gateway.ContextCreateParams{PresetID: "preset-s"})
	if err != nil {
		t.Fatalf("CreateContext: %v", err)
	}
	if created.ContextID == "" {
		t.Fatal("empty context_id")
	}
	if _, err := sb.Append(ctx, gateway.AppendParams{
		ContextID: created.ContextID, Role: "user", Text: "archived needle", PrincipalToken: "tok",
	}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	sealed, err := sb.ArchiveContext(ctx, gateway.ContextArchiveParams{ContextID: created.ContextID})
	if err != nil {
		t.Fatalf("ArchiveContext: %v", err)
	}
	if sealed.Seq != 2 {
		t.Fatalf("seal seq = %d, want 2", sealed.Seq)
	}

	read, err := sb.Read(ctx, gateway.ReadParams{ContextID: created.ContextID, Limit: intPtr(10)})
	if err != nil {
		t.Fatalf("Read archived: %v", err)
	}
	if len(read.Items) != 2 || read.Items[1].Role != "system_summary" ||
		len(read.Items[1].Blocks) != 1 || read.Items[1].Blocks[0].Text != "archive_marker" {
		t.Fatalf("archived read = %+v", read.Items)
	}
	grep, err := sb.Grep(ctx, gateway.GrepParams{ContextID: created.ContextID, Pattern: "archive_marker"})
	if err != nil || len(grep.Matches) != 1 {
		t.Fatalf("archived grep = %+v err=%v", grep, err)
	}

	if _, err := sb.Append(ctx, gateway.AppendParams{
		ContextID: created.ContextID, Role: "user", Text: "after seal", PrincipalToken: "tok",
	}); gateway.ErrCodeOf(err) != gateway.ErrArchivedContext {
		t.Fatalf("append after seal code = %q, want ErrArchivedContext", gateway.ErrCodeOf(err))
	}
	if _, err := sb.ArchiveContext(ctx, gateway.ContextArchiveParams{ContextID: created.ContextID}); gateway.ErrCodeOf(err) != gateway.ErrArchivedContext {
		t.Fatalf("double archive code = %q, want ErrArchivedContext", gateway.ErrCodeOf(err))
	}
	if _, err := sb.Read(ctx, gateway.ReadParams{ContextID: "ctx-missing", Limit: intPtr(10)}); gateway.ErrCodeOf(err) != gateway.ErrContextNotFound {
		t.Fatalf("missing read code = %q, want ErrContextNotFound", gateway.ErrCodeOf(err))
	}
	if _, err := sb.Grep(ctx, gateway.GrepParams{ContextID: "ctx-missing", Pattern: "x"}); gateway.ErrCodeOf(err) != gateway.ErrContextNotFound {
		t.Fatalf("missing grep code = %q, want ErrContextNotFound", gateway.ErrCodeOf(err))
	}
}

func TestContextGrepPaginationIsStable(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}
	created, err := sb.CreateContext(ctx, gateway.ContextCreateParams{PresetID: "preset-s"})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := sb.Append(ctx, gateway.AppendParams{
			ContextID: created.ContextID, Role: "user", Text: "needle", PrincipalToken: "tok",
		}); err != nil {
			t.Fatal(err)
		}
	}
	var seen []int64
	cursor := ""
	for {
		page, err := sb.Grep(ctx, gateway.GrepParams{
			ContextID: created.ContextID, Pattern: "needle", Cursor: cursorPtr(cursor), Limit: intPtr(1),
		})
		if err != nil {
			t.Fatalf("Grep: %v", err)
		}
		if len(page.Matches) != 1 {
			t.Fatalf("page matches = %+v", page.Matches)
		}
		seen = append(seen, page.Matches[0].Seq)
		if !page.HasMore {
			break
		}
		if page.NextCursor == "" {
			t.Fatal("has_more without next_cursor")
		}
		cursor = page.NextCursor
	}
	if len(seen) != 3 || seen[0] != 1 || seen[1] != 2 || seen[2] != 3 {
		t.Fatalf("paged seqs = %v", seen)
	}
}

func cursorPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
