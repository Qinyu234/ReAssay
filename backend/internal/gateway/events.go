package gateway

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// This file is the /rpc/events notification fan-out (api_contract.md §2).
//
// The pinned rules it implements:
//
//   - Notifications carry ids + HLC only, never payloads; clients re-query. The
//     single exception is stream.delta, which is ephemeral and never replayed.
//   - Reconnect is client-driven: the client re-sends `last_seen: {hlc?, seq?}`
//     per stream and the server replays everything after that cursor. The SSE
//     `id:` line carries the same position so `Last-Event-ID` also works.
//   - stream.delta gaps are not repaired by replay; they surface as a
//     context.event_appended notification that makes the client refetch.

// Notification names, pinned by api_contract.md §2.
const (
	NotifySessionChanged    = "session.changed"
	NotifyWaitStateChanged  = "wait_state.changed"
	NotifySnapshotCommitted = "snapshot.committed"
	NotifyContextAppended   = "context.event_appended"
	NotifySpanOpened        = "span.opened"
	NotifySpanClosed        = "span.closed"
	NotifyApprovalRequested = "approval.requested"
	NotifyStreamDelta       = "stream.delta"
	NotifyDriftReconciled   = "drift.reconciled"
)

// notificationNames is the closed set from api_contract.md §2. A producer that
// publishes outside it is a bug, so Publish refuses rather than inventing an
// event the client cannot handle.
var notificationNames = map[string]struct{}{
	NotifySessionChanged:    {},
	NotifyWaitStateChanged:  {},
	NotifySnapshotCommitted: {},
	NotifyContextAppended:   {},
	NotifySpanOpened:        {},
	NotifySpanClosed:        {},
	NotifyApprovalRequested: {},
	NotifyStreamDelta:       {},
	NotifyDriftReconciled:   {},
}

// replayableNames is the set that enters the replay ring. stream.delta is
// deliberately absent: it is ephemeral (api_contract.md §2).
var replayableNames = map[string]bool{
	NotifySessionChanged:    true,
	NotifyWaitStateChanged:  true,
	NotifySnapshotCommitted: true,
	NotifyContextAppended:   true,
	NotifySpanOpened:        true,
	NotifySpanClosed:        true,
	NotifyApprovalRequested: true,
	NotifyDriftReconciled:   true,
}

// Replayable reports whether an event survives a reconnect. An unknown name is
// not replayable.
func Replayable(name string) bool { return replayableNames[name] }

// KnownEvent reports whether name is in the pinned §2 set.
func KnownEvent(name string) bool { _, ok := notificationNames[name]; return ok }

// NotificationRingSize bounds the replay window. At the UI's coalescing rate
// (frontend.md §5.3) this covers several minutes of a busy session; the cost is
// one small struct per slot.
const NotificationRingSize = 1024

// Cursor is the reconnect position: `{ hlc?, seq? }` per api_contract.md §2,
// optionally a bare stream offset (the SSE Last-Event-ID form).
type Cursor struct {
	Hlc *Hlc   `json:"hlc,omitempty"`
	Seq *int64 `json:"seq,omitempty"`
	// offset names a stream position directly and never appears on the wire.
	offset *int64
}

// HasPosition reports whether the cursor names anything at all. A cursor that
// names nothing is a client bug and is refused rather than treated as "from now".
func (c Cursor) HasPosition() bool {
	return c.offset != nil || c.Seq != nil || c.Hlc != nil
}

// Notification is one outbound event.
type Notification struct {
	// ID is the monotonic stream offset, used as the SSE event id.
	ID int64
	// Name is the event name (`session.changed`, ...).
	Name string
	// Data is the ids+HLC payload.
	Data json.RawMessage
	// Seq and Hlc are the cursor keys this event carries, when it has them.
	Seq *int64
	Hlc *Hlc
	// At is the publish time, from the injected clock.
	At time.Time
}

// Hub is the fan-out point: publishers hand it events, SSE handlers subscribe.
//
// Concurrency: one mutex guards the ring and the subscriber set; delivery never
// happens under that mutex, so a slow client cannot stall a publisher.
type Hub struct {
	mu   sync.Mutex
	ring [NotificationRingSize]*Notification
	head int64 // highest stream offset assigned so far
	subs map[*subscriber]struct{}
	now  func() time.Time
}

// subscriber is one SSE connection's channel plus its shutdown signal.
type subscriber struct {
	ch     chan Notification
	closed chan struct{}
}

// NewHub builds a hub with an injected clock.
func NewHub(now func() time.Time) *Hub {
	if now == nil {
		now = time.Now
	}
	return &Hub{subs: make(map[*subscriber]struct{}), now: now}
}

// Publish records a notification in the replay ring (when replayable) and
// delivers it to every subscriber.
func (h *Hub) Publish(name string, data json.RawMessage, seq *int64, hlc *Hlc) Notification {
	if !KnownEvent(name) {
		panic("gateway: invariant violated: publish of unknown notification " + name)
	}
	h.mu.Lock()
	h.head++
	n := Notification{ID: h.head, Name: name, Data: data, Seq: seq, Hlc: hlc, At: h.now()}
	if replayableNames[name] {
		h.ring[n.ID%NotificationRingSize] = &n
	}
	targets := make([]*subscriber, 0, len(h.subs))
	for s := range h.subs {
		targets = append(targets, s)
	}
	h.mu.Unlock()

	for _, s := range targets {
		select {
		case s.ch <- n:
		default:
			// A subscriber that cannot keep up is dropped rather than allowed to
			// stall the publisher; the client reconnects and replays by cursor.
			h.drop(s)
		}
	}
	return n
}

// drop removes a subscriber and closes its channel exactly once.
func (h *Hub) drop(s *subscriber) {
	h.mu.Lock()
	if _, ok := h.subs[s]; !ok {
		h.mu.Unlock()
		return
	}
	delete(h.subs, s)
	h.mu.Unlock()
	close(s.closed)
}

// Subscribe registers a listener and returns its stream plus a cancel func.
func (h *Hub) Subscribe() (<-chan Notification, func()) {
	s := &subscriber{
		ch:     make(chan Notification, NotificationRingSize),
		closed: make(chan struct{}),
	}
	h.mu.Lock()
	h.subs[s] = struct{}{}
	h.mu.Unlock()
	return s.ch, func() { h.drop(s) }
}

// Head returns the current stream offset (the id the next event will carry).
func (h *Hub) Head() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.head
}

// Replay returns the events strictly after cursor, and whether the cursor was
// still within the ring.
//
// A nil cursor means "from now": no events, resuming at the current head. A cursor
// that has aged out returns gap=true and no events — the contract's recovery is
// "re-query", never a silent partial replay.
func (h *Hub) Replay(cursor *Cursor) (events []Notification, gap bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if cursor == nil {
		return nil, false
	}
	from, ok := h.offsetFor(cursor)
	if !ok {
		return nil, true
	}
	if from > h.head {
		return nil, true
	}
	oldest := h.oldestOffset()
	if from+1 < oldest {
		return nil, true
	}
	for id := from + 1; id <= h.head; id++ {
		if id < oldest {
			return nil, true
		}
		if n := h.ring[id%NotificationRingSize]; n != nil && n.ID == id {
			events = append(events, *n)
		}
	}
	return events, false
}

// offsetFor resolves a cursor to the stream position it names.
func (h *Hub) offsetFor(cursor *Cursor) (int64, bool) {
	if cursor.offset != nil {
		if *cursor.offset > h.head || *cursor.offset < h.oldestOffset()-1 {
			return 0, false
		}
		return *cursor.offset, true
	}
	best, found := int64(-1), false
	if cursor.Seq != nil {
		if id, ok := h.findBySeq(*cursor.Seq); ok {
			best, found = id, true
		}
	}
	if cursor.Hlc != nil {
		// The newest event at or before this HLC is the resume point; everything
		// after it is replayed.
		if id, ok := h.findAtOrBeforeHlc(*cursor.Hlc); ok && id > best {
			best, found = id, true
		}
	}
	if !found || best < 0 {
		return 0, false
	}
	if best < h.oldestOffset()-1 {
		return 0, false
	}
	return best, true
}

// findBySeq finds the stream offset of the newest event carrying seq.
func (h *Hub) findBySeq(seq int64) (int64, bool) {
	var best int64
	found := false
	for _, n := range h.ring {
		if n != nil && n.Seq != nil && *n.Seq == seq && n.ID > best {
			best, found = n.ID, true
		}
	}
	return best, found
}

// findAtOrBeforeHlc finds the newest event whose HLC is <= hlc, so replay starts
// immediately after it.
func (h *Hub) findAtOrBeforeHlc(hlc Hlc) (int64, bool) {
	var best int64
	found := false
	for _, n := range h.ring {
		if n == nil || n.Hlc == nil {
			continue
		}
		if !hlcLess(hlc, *n.Hlc) && n.ID > best {
			best, found = n.ID, true
		}
	}
	return best, found
}

// oldestOffset is the smallest offset still retained in the ring.
func (h *Hub) oldestOffset() int64 {
	if h.head <= NotificationRingSize {
		return 1
	}
	return h.head - NotificationRingSize + 1
}

// hlcLess reports a < b in (wall_ms, counter) order.
func hlcLess(a, b Hlc) bool {
	if a.WallMs != b.WallMs {
		return a.WallMs < b.WallMs
	}
	return a.Counter < b.Counter
}

// Snapshot returns a copy of the retained events, oldest first (tests/diagnostics).
func (h *Hub) Snapshot() []Notification {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]Notification, 0, len(h.ring))
	for id := h.oldestOffset(); id <= h.head; id++ {
		if n := h.ring[id%NotificationRingSize]; n != nil && n.ID == id {
			out = append(out, *n)
		}
	}
	return out
}

// FormatSSE renders one notification as an SSE frame.
func FormatSSE(n Notification) (string, error) {
	payload, err := ssePayload(n)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", n.ID, n.Name, payload), nil
}

// ssePayload builds the JSON body: the event name plus its ids+HLC payload,
// wrapped so a client can read `event` from the frame and `data.id` from the body.
func ssePayload(n Notification) ([]byte, error) {
	return json.Marshal(struct {
		ID   int64           `json:"id"`
		Name string          `json:"name"`
		Data json.RawMessage `json:"data"`
	}{n.ID, n.Name, n.Data})
}
