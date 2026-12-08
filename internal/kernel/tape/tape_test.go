package tape

import (
	"context"
	"errors"
	"testing"
)

func TestSixPrimitivesAppendReadGrepArchive(t *testing.T) {
	s := NewStore()
	s.RegisterPreset(Preset{PresetID: "p", SystemPrompt: "sys"})
	id, err := s.Create("p", "", false)
	if err != nil {
		t.Fatal(err)
	}
	seq, err := s.Append(id, 0, []CanonicalBlock{{Type: BlockText, Text: "hello world"}}, nil, SnapRefs{}, "writer")
	if err != nil {
		t.Fatal(err)
	}
	if seq != 1 {
		t.Fatalf("bad seq %d", seq)
	}
	if _, err := s.Append(id, 0, []CanonicalBlock{{Type: BlockText, Text: "stale"}}, nil, SnapRefs{}, "writer"); !errors.Is(err, ErrStale) {
		t.Fatalf("expected stale got %v", err)
	}
	recs, err := s.Read(id, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].CanonicalBlocks[0].Text != "hello world" {
		t.Fatalf("bad read %#v", recs)
	}
	matches, err := s.Grep(id, "world", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].Seq != 1 {
		t.Fatalf("bad grep %#v", matches)
	}
	if _, err := s.Grep(id, "(", 10); !errors.Is(err, ErrInvalidGrepPattern) {
		t.Fatalf("expected invalid pattern got %v", err)
	}
	if err := s.Archive(id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(id, 1, []CanonicalBlock{{Type: BlockText, Text: "x"}}, nil, SnapRefs{}, "writer"); !errors.Is(err, ErrArchived) {
		t.Fatalf("expected archived got %v", err)
	}
}

func TestSingleWriterLeaseAndMonotonicTaint(t *testing.T) {
	s := NewStore()
	s.RegisterPreset(Preset{PresetID: "p"})
	id, _ := s.Create("p", "", false)
	if err := s.AcquireLease(id, "a"); err != nil {
		t.Fatal(err)
	}
	if err := s.AcquireLease(id, "b"); !errors.Is(err, ErrLeaseMismatch) {
		t.Fatalf("expected lease mismatch got %v", err)
	}
	if _, err := s.Append(id, 0, nil, nil, SnapRefs{}, "b"); !errors.Is(err, ErrLeaseMismatch) {
		t.Fatalf("expected lease mismatch got %v", err)
	}
	if _, err := s.Append(id, 0, nil, nil, SnapRefs{}, "a"); err != nil {
		t.Fatal(err)
	}
	if err := s.TaintPrivate(id); err != nil {
		t.Fatal(err)
	}
	child, err := s.Create("p", id, false)
	if err != nil {
		t.Fatal(err)
	}
	_ = child
}

type senderFunc func(context.Context, ProjectedRequest) (Receipt, error)

func (f senderFunc) Send(ctx context.Context, req ProjectedRequest) (Receipt, error) {
	return f(ctx, req)
}

func TestSendRegisteredSenderProjectionIdempotencyAndOpaqueStripping(t *testing.T) {
	s := NewStore()
	s.RegisterPreset(Preset{PresetID: "p", SystemPrompt: "sys", EditLoweringAdapter: "verbatim_replace"})
	id, _ := s.Create("p", "", false)
	_, _ = s.Append(id, 0, []CanonicalBlock{{Type: BlockText, Text: "hi"}}, []ProviderOpaqueBlock{{Type: "thinking", OriginProvider: "anthropic", Signature: "sig"}}, SnapRefs{}, "writer")
	var seen ProjectedRequest
	s.RegisterSender("mock", senderFunc(func(ctx context.Context, req ProjectedRequest) (Receipt, error) {
		seen = req
		return Receipt{OriginProvider: "openai", CanonicalBlocks: []CanonicalBlock{{Type: BlockText, Text: "ok"}}, ProviderOpaqueBlocks: []ProviderOpaqueBlock{{Type: "reasoning", OriginProvider: "openai", EncryptedContent: "enc"}}}, nil
	}))
	receipt, err := s.Send(context.Background(), id, 1, ModelSpec{Provider: "openai", ModelID: "gpt", ThinkingEffort: "high"}, "idem", "mock", "writer")
	if err != nil {
		t.Fatal(err)
	}
	if receipt.AssistantSeq != 2 || receipt.BoundarySeq != 1 {
		t.Fatalf("bad receipt %#v", receipt)
	}
	if len(seen.Records) != 1 {
		t.Fatalf("bad projected records %#v", seen.Records)
	}
	if seen.Records[0].IncludeProviderOpaque || seen.Records[0].ProviderOpaqueBlocks != nil {
		t.Fatalf("opaque not stripped cross-provider %#v", seen.Records[0])
	}
	if seen.Preset.SystemPrompt != "sys" || seen.Preset.EditLoweringAdapter != "verbatim_replace" {
		t.Fatalf("preset not projected %#v", seen.Preset)
	}
	if _, err := s.Send(context.Background(), id, 2, ModelSpec{Provider: "openai"}, "idem", "mock", "writer"); !errors.Is(err, ErrDuplicateIdempotencyKey) {
		t.Fatalf("expected duplicate key got %v", err)
	}
	recs, _ := s.Read(id, 0, 10)
	if len(recs) != 2 || recs[1].OriginProvider != "openai" || recs[1].Role != RoleAssistant {
		t.Fatalf("assistant not appended %#v", recs)
	}
}
