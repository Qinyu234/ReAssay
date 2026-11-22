package host

// 事件：链的追加变成 SSE。
//
// 切片 1 没有 fsman 回调，所以事件由**轮询链文件**产生（core/HOST-API.md
// §4.1 记录在案的临时手段）。轮询用增量 tailer：记住上次读到的字节偏移，
// 只读新追加的整行；文件比上次短（被截断/重写）才从 0 重来。
//
// hub 保留最近 512 条事件供断线重连补发。慢客户端不拖住别人：每个订阅者
// 一个容量 64 的 channel，写满就直接断开它；客户端会带着 after 重连。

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

// eventWindow 是 hub 保留的事件条数，也是 after 能补发的上界。
const eventWindow = 512

// subscriberBuffer 是每个连接的缓冲深度；写满即断线。
const subscriberBuffer = 64

// heartbeat 是 SSE 心跳间隔。
const heartbeat = 15 * time.Second

// pollInterval 是链文件的轮询间隔。
const pollInterval = 200 * time.Millisecond

// event 是 SSE 的封套。data 对 chain/record 而言就是 world.Record 本身。
type event struct {
	Seq    int64  `json:"seq"`
	Type   string `json:"type"`
	Time   int64  `json:"time"`
	Data   any    `json:"data"`
	Source string `json:"source"`
}

// hub 是进程内的事件日志 + 订阅表。seq 从 1 起、只增不减。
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

// publish 分配事件序号、写进窗口，再非阻塞地扇出。
// 订阅者 channel 满 = 这个客户端跟不上，删掉并关闭它。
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
		// 只保留尾部；把前面的丢给 GC，别让底层数组一直拖住旧记录。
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

// subscription 是一次订阅：断线后要补发的 backlog、一个可选的 gap 标记，
// 以及之后实时事件走的那条 channel。
type subscription struct {
	ch      chan event
	backlog []event
	gap     int64
}

// subscribe 在锁内同时取历史快照和注册实时 channel，两者之间不会漏事件。
// after 比窗口还旧时，gap 是已经永久错过的事件条数。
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
		// 窗口最老是 oldest；after 之后、oldest 之前的事件已经丢了。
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

// unsubscribe 摘掉一个订阅者。已经被 publish 因写满而关闭的 channel 不会
// 再被关第二次。
func (h *hub) unsubscribe(ch chan event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
}

// close 结束全部订阅者，让 SSE handler 退出。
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

// poll 每 200 ms 增量读一次链文件。offset 是下一次开始读的字节位置。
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

// readNew 从 offset 起读完整行并广播，返回新的偏移。
//
// 只消费到最后一个换行符为止：链追加是「写一行 + fsync」，轮询可能撞见
// 写了一半的行，那一行留到下次再读（offset 不前进），不能当坏行丢掉。
// 文件比 offset 短说明被截断或重写，从头再来。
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
			// 没有换行符的尾行（含 io.EOF）：可能还在写，留着。
			break
		}
		consumed += int64(len(line))
		line = line[:len(line)-1]
		if len(line) == 0 {
			continue
		}
		var record world.Record
		if err := json.Unmarshal(line, &record); err != nil {
			// 链在运行中被外部改坏：跳过这一行，不编造事件，也不停掉别人。
			continue
		}
		s.hub.publish(record)
	}
	return offset + consumed
}

// handleEvents 是 GET /api/events?after=。
//
// after 是客户端见过的最高事件 seq。先按窗口补发缺口（补不了就发 gap），
// 再接实时。每个连接一条独立 channel，满了由 hub 断开。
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
	// 立刻写一行，让客户端（和中间的代理）知道这条流是活的：心跳要等 15 秒，
	// 空流在这之前和「连上了但没数据」分不出来。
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

// writeEvent 按 SSE 的三行格式写一条事件；JSON 不含换行，data 是单行。
func writeEvent(w http.ResponseWriter, ev event) {
	payload, err := json.Marshal(ev)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Type, payload)
}
