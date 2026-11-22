package host

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"reassay/world"
)

const eventWindow = 512

const subscriberBuffer = 64

const heartbeat = 15 * time.Second

const pollInterval = 200 * time.Millisecond

type event struct {
	Seq    int64  `json:"seq"`
	Type   string `json:"type"`
	Time   int64  `json:"time"`
	Data   any    `json:"data"`
	Source string `json:"source"`
}

type hub struct {
	mu     sync.Mutex
	events []event
	seq    int64
	subs   map[chan event]struct{}
	closed bool
}

func newHub() *hub {
	return &hub{subs: make(map[chan event]struct{})}
}

func (h *hub) publish(record world.Record) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.seq++
	at := time.Now().UnixMilli()
	if !record.At.IsZero() {
		at = record.At.UnixMilli()
	}
	ev := event{
		Seq: h.seq, Type: "chain/record", Time: at,
		Data: record, Source: "actual",
	}
	h.events = append(h.events, ev)
	if len(h.events) > eventWindow {
		h.events = append([]event(nil), h.events[len(h.events)-eventWindow:]...)
	}
	for ch := range h.subs {
		select {
		case ch <- ev:
		default:
			delete(h.subs, ch)
			close(ch)
		}
	}
}

type subscription struct {
	ch      chan event
	backlog []event
	gap     int64
}

func (h *hub) subscribe(after int64) subscription {
	h.mu.Lock()
	defer h.mu.Unlock()
	sub := subscription{ch: make(chan event, subscriberBuffer)}
	if h.closed {
		close(sub.ch)
		return sub
	}
	if len(h.events) > 0 {
		oldest := h.events[0].Seq
		if after < oldest-1 {
			sub.gap = oldest - 1 - after
		}
		for _, ev := range h.events {
			if ev.Seq > after {
				sub.backlog = append(sub.backlog, ev)
			}
		}
	}
	h.subs[sub.ch] = struct{}{}
	return sub
}

func (h *hub) unsubscribe(ch chan event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
}

func (h *hub) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for ch := range h.subs {
		close(ch)
	}
	h.subs = nil
	h.events = nil
}

func (s *Server) poll() {
	defer s.wg.Done()
	offset := s.readNew(0)
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			offset = s.readNew(offset)
		}
	}
}

func (s *Server) readNew(offset int64) int64 {
	f, err := os.Open(s.k.Chain().Path())
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		return offset
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return offset
	}
	if info.Size() < offset {
		offset = 0
	}
	if info.Size() == offset {
		return offset
	}
	if _, err := f.Seek(offset, 0); err != nil {
		return offset
	}

	reader := bufio.NewReaderSize(f, 64*1024)
	consumed := int64(0)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		consumed += int64(len(line))
		line = line[:len(line)-1]
		if len(line) == 0 {
			continue
		}
		var record world.Record
		if err := json.Unmarshal(line, &record); err != nil {
			continue
		}
		s.hub.publish(record)
	}
	return offset + consumed
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	after := int64(0)
	if raw := r.URL.Query().Get("after"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "bad after")
			return
		}
		after = parsed
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unavailable")
		return
	}

	sub := s.hub.subscribe(after)
	defer s.hub.unsubscribe(sub.ch)

	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	if sub.gap > 0 {
		fmt.Fprintf(w, "event: gap\ndata: {\"skipped\":%d}\n\n", sub.gap)
	}
	for _, ev := range sub.backlog {
		writeEvent(w, ev)
	}
	flusher.Flush()

	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-sub.ch:
			if !ok {
				return
			}
			writeEvent(w, ev)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func writeEvent(w http.ResponseWriter, ev event) {
	payload, err := json.Marshal(ev)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Type, payload)
}
