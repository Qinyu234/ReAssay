package gateway

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"
)

const testAdminByte = 0x5a

const testNowMs int64 = 1_700_000_000_000

const testPort = 53121

func testServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(Options{
		Backend: NullBackend{},
		Admin:   MintForTest(testAdminByte),
		Port:    testPort,
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:     fixedClock(),
		SSEHold: time.Hour,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func fixedClock() func() time.Time {
	at := time.UnixMilli(testNowMs)
	return func() time.Time { return at }
}

func cryptoRandReader(t *testing.T) io.Reader {
	t.Helper()
	if rand.Reader == nil {
		t.Fatal("crypto/rand.Reader is nil")
	}
	return rand.Reader
}

type shortReader struct{ have int }

func (r *shortReader) Read(p []byte) (int, error) {
	if r.have <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if n > r.have {
		n = r.have
	}
	for i := 0; i < n; i++ {
		p[i] = 0x11
	}

	r.have -= n
	return n, nil
}

type fakeEngine struct {
	tickets map[string]*fakeTicket
	nowMs   int64

	execErr error

	rowsOverride *int64
}

type fakeTicket struct {
	consumed    int
	expiresAtMs int64
	revoked     int
	turnExpMs   int64
	waitState   string
	missingTurn bool
}

func newFakeEngine(tickets map[string]*fakeTicket) *fakeEngine {
	return &fakeEngine{tickets: tickets, nowMs: testNowMs}
}

func (f *fakeEngine) ExecUpdate(ctx context.Context, query string, args ...any) (int64, error) {
	if f.execErr != nil {
		return 0, f.execErr
	}
	if len(args) != 3 {
		return 0, errArgs
	}
	ticketID, _ := args[0].(string)
	t, ok := f.tickets[ticketID]
	if !ok {
		return 0, nil
	}
	if f.rowsOverride != nil {
		return *f.rowsOverride, nil
	}
	expiry, _ := args[1].(int64)
	if t.consumed != 0 || t.expiresAtMs <= expiry || t.missingTurn {
		return 0, nil
	}
	if t.revoked != 0 || t.turnExpMs <= expiry || t.waitState != execReadyState {
		return 0, nil
	}
	t.consumed = 1
	return 1, nil
}

func (f *fakeEngine) QueryRow(ctx context.Context, query string, args ...any) rowScanner {
	ticketID, _ := args[0].(string)
	t, ok := f.tickets[ticketID]
	if !ok {
		return fakeRow{err: errNoRows}
	}
	return fakeRow{values: []any{t.consumed, t.expiresAtMs, t.revoked, t.turnExpMs, t.waitState}}
}

func (f *fakeEngine) NowMs() int64 { return f.nowMs }

type fakeRow struct {
	values []any
	err    error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(dest) != len(r.values) {
		return errColumnCount
	}
	for i, d := range dest {
		if err := assign(d, r.values[i]); err != nil {
			return err
		}
	}
	return nil
}

func assign(dest, value any) error {
	switch d := dest.(type) {
	case *int:
		v, ok := value.(int)
		if !ok {
			return errColumnCount
		}
		*d = v
	case *int64:
		v, ok := value.(int64)
		if !ok {
			return errColumnCount
		}
		*d = v
	case **int:
		v, ok := value.(int)
		if !ok {
			return errColumnCount
		}
		*d = &v
	case **int64:
		v, ok := value.(int64)
		if !ok {
			return errColumnCount
		}
		*d = &v
	case **string:
		v, ok := value.(string)
		if !ok {
			return errColumnCount
		}
		*d = &v
	default:
		return errColumnCount
	}
	return nil
}

type recordingBackend struct {
	called   string
	lastCall json.RawMessage
	err      error
}

func (b *recordingBackend) ListRoots(ctx context.Context, p ListRootsParams) (ListRootsResult, error) {
	b.record("workspace.list_roots", p)
	return ListRootsResult{Roots: []Root{{MountPath: "p/fs_1", HostPath: "/h", IsPrivate: 1, Live: true}}}, b.err
}

func (b *recordingBackend) Query(ctx context.Context, p QueryParams) (QueryResult, error) {
	b.record("eh.query", p)
	return QueryResult{Items: []TxLogRow{}, HasMore: false}, b.err
}

func (b *recordingBackend) Diff(ctx context.Context, p DiffParams) (DiffResult, error) {
	b.record("eh.diff", p)
	return DiffResult{ChangedPaths: []ChangedPath{}}, b.err
}

func (b *recordingBackend) Reconstruct(ctx context.Context, p ReconstructParams) (ReconstructResult, error) {
	b.record("eh.reconstruct", p)
	return ReconstructResult{SnapID: p.SnapID}, b.err
}

func (b *recordingBackend) Replay(ctx context.Context, p ReplayParams) (ReplayResult, error) {
	b.record("eh.replay", p)
	return ReplayResult{Mode: "state_scrub"}, b.err
}

func (b *recordingBackend) Fork(ctx context.Context, p ForkParams) (ForkResult, error) {
	b.record("eh.fork", p)
	return ForkResult{BranchID: "b1"}, b.err
}

func (b *recordingBackend) RollbackTo(ctx context.Context, p RollbackParams) (RollbackResult, error) {
	b.record("eh.rollback_to", p)
	return RollbackResult{NewSnapID: "s1"}, b.err
}

func (b *recordingBackend) ListBranches(ctx context.Context, p ListBranchesParams) (ListBranchesResult, error) {
	b.record("branch.list", p)
	return ListBranchesResult{Branches: []Branch{}}, b.err
}

func (b *recordingBackend) Preset(ctx context.Context, p PresetParams) (PresetResult, error) {
	b.record("tools/call", p)
	return PresetResult{Output: map[string]any{"ok": true}}, b.err
}

func (b *recordingBackend) CreateSession(ctx context.Context, p SessionCreateParams) (SessionCreateResult, error) {
	b.record("session.create", p)
	return SessionCreateResult{SessionID: "s1", ActiveContextID: "ctx_1"}, b.err
}

func (b *recordingBackend) ListSessions(ctx context.Context, p ListSessionsParams) (ListSessionsResult, error) {
	b.record("session.list", p)
	return ListSessionsResult{Items: []SessionRow{}}, b.err
}

func (b *recordingBackend) GetSession(ctx context.Context, p GetSessionParams) (SessionResult, error) {
	b.record("session.get", p)
	return SessionResult{SessionID: p.SessionID}, b.err
}

func (b *recordingBackend) ResumeSession(ctx context.Context, p SessionResumeParams) (SessionResumeResult, error) {
	b.record("session.resume", p)
	return SessionResumeResult{SessionID: p.SessionID, WaitState: "Ready"}, b.err
}

func (b *recordingBackend) CompactSession(ctx context.Context, p SessionCompactParams) (SessionCompactResult, error) {
	b.record("session.compact", p)
	return SessionCompactResult{OldContextID: "ctx_1", NewContextID: "ctx_2", HandoffSeq: 1, Hlc: Hlc{}}, b.err
}

func (b *recordingBackend) GetGrants(ctx context.Context, p GetGrantsParams) (GrantsResult, error) {
	b.record("session.grant.get", p)
	return GrantsResult{Grants: []Grant{}}, b.err
}

func (b *recordingBackend) AppendSession(ctx context.Context, p SessionAppendParams) (SessionAppendResult, error) {
	b.record("session.append", p)
	return SessionAppendResult{SessionSeq: 1}, b.err
}

func (b *recordingBackend) ReadSession(ctx context.Context, p SessionReadParams) (SessionReadResult, error) {
	b.record("session.read", p)
	return SessionReadResult{Items: []SessionEntry{}}, b.err
}

func (b *recordingBackend) GrepSession(ctx context.Context, p SessionGrepParams) (SessionGrepResult, error) {
	b.record("session.grep", p)
	return SessionGrepResult{Items: []SessionEntry{}}, b.err
}

func (b *recordingBackend) GlobSession(ctx context.Context, p SessionGlobParams) (SessionGlobResult, error) {
	b.record("session.glob", p)
	return SessionGlobResult{Items: []SessionEntry{}}, b.err
}

func (b *recordingBackend) ArchiveSession(ctx context.Context, p SessionArchiveParams) (SessionArchiveResult, error) {
	b.record("session.archive", p)
	return SessionArchiveResult{SessionSeq: 1}, b.err
}

func (b *recordingBackend) CreateContext(ctx context.Context, p ContextCreateParams) (ContextCreateResult, error) {
	b.record("context.create", p)
	return ContextCreateResult{ContextID: "ctx_1"}, b.err
}

func (b *recordingBackend) Read(ctx context.Context, p ReadParams) (ReadResult, error) {
	b.record("context.read", p)
	return ReadResult{Items: []ContextEvent{}, BoundarySeq: 0}, b.err
}

func (b *recordingBackend) Grep(ctx context.Context, p GrepParams) (GrepResult, error) {
	b.record("context.grep", p)
	return GrepResult{Matches: []GrepMatch{}}, b.err
}

func (b *recordingBackend) Append(ctx context.Context, p AppendParams) (AppendResult, error) {
	b.record("context.append", p)
	return AppendResult{Seq: 1}, b.err
}

func (b *recordingBackend) Send(ctx context.Context, p SendParams) (SendResult, error) {
	b.record("context.send", p)
	return SendResult{ReservationID: "r1", Status: "IN_FLIGHT"}, b.err
}

func (b *recordingBackend) ArchiveContext(ctx context.Context, p ContextArchiveParams) (ContextArchiveResult, error) {
	b.record("context.archive", p)
	return ContextArchiveResult{Seq: 1}, b.err
}

func (b *recordingBackend) ListTickets(ctx context.Context, p ListTicketsParams) (ListTicketsResult, error) {
	b.record("approval.list", p)
	return ListTicketsResult{Items: []Ticket{}}, b.err
}

func (b *recordingBackend) Decide(ctx context.Context, p DecideParams) (DecideResult, error) {
	b.record("approval.decide", p)
	return DecideResult{TicketID: p.TicketID, Status: "approved"}, b.err
}

func (b *recordingBackend) Cat(ctx context.Context, p CatParams) (CatResult, error) {
	b.record("fs_cat", p)
	return CatResult{ContentBase64: "AA=="}, b.err
}

func (b *recordingBackend) SedRange(ctx context.Context, p SedRangeParams) (SedRangeResult, error) {
	b.record("fs_sed_r", p)
	return SedRangeResult{Lines: []string{}, TotalLines: 0}, b.err
}

func (b *recordingBackend) MetaList(ctx context.Context, p MetaListParams) (json.RawMessage, error) {
	b.record("meta.list", p)
	return json.RawMessage(`{"items":[]}`), b.err
}

func (b *recordingBackend) MetaUpsert(ctx context.Context, p MetaUpsertParams) (json.RawMessage, error) {
	b.record("meta.upsert", p)
	return json.RawMessage(`{"ok":true}`), b.err
}

func (b *recordingBackend) MetaAddRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	b.record("meta.roots.add", p)
	return json.RawMessage(`{"ok":true}`), b.err
}

func (b *recordingBackend) MetaRemoveRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	b.record("meta.roots.remove", p)
	return json.RawMessage(`{"ok":true}`), b.err
}

func (b *recordingBackend) BranchHead(ctx context.Context, p BranchHeadParams) (BranchHeadResult, error) {
	b.record("branch.head", p)
	return BranchHeadResult{BranchID: p.BranchID, HeadSnapID: "s1", VersionSeq: 1, Hlc: Hlc{}}, b.err
}

func (b *recordingBackend) SnapshotGet(ctx context.Context, p SnapshotGetParams) (SnapshotGetResult, error) {
	b.record("snapshot.get", p)
	return SnapshotGetResult{SnapID: p.SnapID, WPID: "w1", RootTreeSHA256: "00", Hlc: Hlc{}}, b.err
}

func (b *recordingBackend) TreeList(ctx context.Context, p TreeListParams) (TreeListResult, error) {
	b.record("tree.list", p)
	return TreeListResult{Items: []TreeEntry{}}, b.err
}

func (b *recordingBackend) TraceQuery(ctx context.Context, p TraceQueryParams) (TraceQueryResult, error) {
	b.record("trace.query", p)
	return TraceQueryResult{Items: []SpanRow{}, Events: []SpanEventRow{}}, b.err
}

func (b *recordingBackend) FsGrep(ctx context.Context, p FsGrepParams) (FsGrepResult, error) {
	b.record("fs.grep", p)
	return FsGrepResult{Items: []FsGrepHit{}}, b.err
}

func (b *recordingBackend) record(method string, params any) {
	b.called = method
	if raw, err := json.Marshal(params); err == nil {
		b.lastCall = raw
	}
}
