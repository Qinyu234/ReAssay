package gateway

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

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

func Replayable(name string) bool { return replayableNames[name] }

func KnownEvent(name string) bool { _, ok := notificationNames[name]; return ok }

const NotificationRingSize = 1024

type Cursor struct {
	Hlc *Hlc   `json:"hlc,omitempty"`
	Seq *int64 `json:"seq,omitempty"`

	offset *int64
}

func (c Cursor) HasPosition() bool {
	return c.offset != nil || c.Seq != nil || c.Hlc != nil
}

type Notification struct {
	ID int64

	Name string

	Data json.RawMessage

	Seq *int64
	Hlc *Hlc

	At time.Time
}

type Hub struct {
	mu   sync.Mutex
	ring [NotificationRingSize]*Notification
	head int64
	subs map[*subscriber]struct{}
	now  func() time.Time
}

type subscriber struct {
	ch     chan Notification
	closed chan struct{}
}

func NewHub(now func() time.Time) *Hub {
	if now == nil {
		now = time.Now
	}
	return &Hub{subs: make(map[*subscriber]struct{}), now: now}
}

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

			h.drop(s)
		}
	}
	return n
}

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

func (h *Hub) Head() int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.head
}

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

func (h *Hub) oldestOffset() int64 {
	if h.head <= NotificationRingSize {
		return 1
	}
	return h.head - NotificationRingSize + 1
}

func hlcLess(a, b Hlc) bool {
	if a.WallMs != b.WallMs {
		return a.WallMs < b.WallMs
	}
	return a.Counter < b.Counter
}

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

func FormatSSE(n Notification) (string, error) {
	payload, err := ssePayload(n)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", n.ID, n.Name, payload), nil
}

func ssePayload(n Notification) ([]byte, error) {
	return json.Marshal(struct {
		ID   int64           `json:"id"`
		Name string          `json:"name"`
		Data json.RawMessage `json:"data"`
	}{n.ID, n.Name, n.Data})
}
