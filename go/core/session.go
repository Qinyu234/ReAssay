package core

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// Session 是一条线程：append-only 的记录链，加上一个 head 指针。
//
// 只有三个动作：
//
//	append   接在当前 head 后面
//	fork     把 head 移到某个历史点，然后从那里长出新的一段
//	切除后缀 把 head 移回去——机制上和 fork 是同一个动作，只差接下来 append 什么
//
// 重启不是第四个动作。重启只是重新打开同一条链：head 还在原处，root 还是这个名字。
// 这也是为什么它必须能落成一个文件——「能重启」不是靠内存里对象还在。
//
// 缓存命中、恢复、并发，都长在这上面，不是它旁边的第二套机制。
// 曾经有过一套「座位表」：那是给服务端的隐藏状态建模，观察不到也影响不了，
// 已经删掉（理由见 core/WIRE-SPEC.md Q17）。

// SessionOp 是链上事件的种类。
type SessionOp string

const (
	// OpAppend 追加一条记录。
	OpAppend SessionOp = "append"
	// OpCheckout 把 head 移到一条已存在的记录上。
	OpCheckout SessionOp = "checkout"
)

// event 是链上的一个事件。它同时是持久化格式的一行。
type event struct {
	Op   SessionOp `json:"op"`
	Root string    `json:"root"`
	Rec  *Record   `json:"rec,omitempty"`
	Head string    `json:"head,omitempty"`
}

// Session 是一条线程。零值不可用，用 Open。
type Session struct {
	mu     sync.Mutex
	root   string
	head   string
	nodes  map[string]Record
	events []event
}

// Open 打开一条线程。root 是它的名字，重启后必须还是同一个。
func Open(root string) (*Session, error) {
	if root == "" {
		return nil, fmt.Errorf("线程必须有名字：没有名字就没法在重启后找回它")
	}
	return &Session{root: root, nodes: map[string]Record{}}, nil
}

// Root 是线程的名字。
func (s *Session) Root() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.root
}

// Head 是当前位置。空字符串表示还没有任何记录。
func (s *Session) Head() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.head
}

// Get 取一条记录。被切掉的后缀也还在——链是 append-only。
func (s *Session) Get(id string) (Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.nodes[id]
	return r, ok
}

// Append 把一条记录接在当前 head 后面，并把 head 移过去。
//
// 它要求 r.Parents 恰好是 [head]（空线程时必须是空）。
// 为什么不让调用方随便指定父节点：父节点决定「接在哪」，
// 如果这里能自由指定，同一份记录就能接出两种历史，链就不再是链了。
// 想接在别处，先 Checkout。
//
// 合并（多个父节点）明确不支持。不支持就不假装支持。
func (s *Session) Append(r Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, err := NewRecord(r)
	if err != nil {
		return err
	}
	if _, dup := s.nodes[rec.ID]; dup {
		return fmt.Errorf("记录 %s 已经在链上", rec.ID)
	}
	if err := s.checkParent(rec); err != nil {
		return err
	}
	return s.apply(event{Op: OpAppend, Root: s.root, Rec: &rec})
}

// Checkout 把 head 移到一条已存在的记录上。
//
// fork 和「切除后缀」都是它：
//   - 切到更早的点，再 append 新的 → 分叉
//   - 切到更早的点，把中间那段丢掉不用 → 切除后缀
//
// 中间那段不会被删除。它仍然可以 Get 到、可以再 Checkout 回来，
// 只是不在当前路径上。append-only 的意思是「不删」，不是「不能回头」。
func (s *Session) Checkout(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.nodes[id]; !ok {
		return fmt.Errorf("链上没有记录 %s，不能把它设为 head", id)
	}
	if s.head == id {
		return nil
	}
	return s.apply(event{Op: OpCheckout, Root: s.root, Head: id})
}

// Path 返回从最老到 id 的一串记录（含 id 自己）。
//
// 这是「这一段前缀」的确切含义：路径就是历史，不是比较出来的相似度。
func (s *Session) Path(id string) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var rev []Record
	cur := id
	for cur != "" {
		r, ok := s.nodes[cur]
		if !ok {
			return nil, fmt.Errorf("链上没有记录 %s", cur)
		}
		rev = append(rev, r)
		if len(r.Parents) == 0 {
			break
		}
		cur = r.Parents[0]
	}
	out := make([]Record, 0, len(rev))
	for i := len(rev) - 1; i >= 0; i-- {
		out = append(out, rev[i])
	}
	return out, nil
}

// Save 把整条链写成事件流。它写的是**发生过的事**，不是最终状态——
// 所以「切过后缀」这件事会原样留在文件里，重启后 head 才回得到原处。
func (s *Session) Save(w io.Writer) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bw := bufio.NewWriter(w)
	enc := json.NewEncoder(bw)
	for _, ev := range s.events {
		if err := enc.Encode(ev); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// Load 从事件流恢复一条线程。链的内容和 head 都按事件顺序重放出来。
func Load(r io.Reader) (*Session, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	var s *Session
	lineNo := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		lineNo++
		var ev event
		if err := json.Unmarshal(line, &ev); err != nil {
			return nil, fmt.Errorf("事件流第 %d 行读不出来：%w", lineNo, err)
		}
		if s == nil {
			var err error
			if s, err = Open(ev.Root); err != nil {
				return nil, err
			}
		}
		if ev.Root != s.root {
			return nil, fmt.Errorf("同一份事件流里混了两个线程：%s 和 %s", s.root, ev.Root)
		}
		if err := s.apply(ev); err != nil {
			return nil, err
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if s == nil {
		return nil, fmt.Errorf("事件流是空的")
	}
	return s, nil
}

// apply 落一个事件。所有状态变化只从这里发生。
func (s *Session) apply(ev event) error {
	switch ev.Op {
	case OpAppend:
		if ev.Rec == nil {
			return fmt.Errorf("append 事件没有记录")
		}
		rec := *ev.Rec
		if err := s.checkParent(rec); err != nil {
			return err
		}
		if _, dup := s.nodes[rec.ID]; dup {
			return fmt.Errorf("记录 %s 重复", rec.ID)
		}
		s.nodes[rec.ID] = rec
		s.head = rec.ID
		s.events = append(s.events, ev)

	case OpCheckout:
		if _, ok := s.nodes[ev.Head]; !ok {
			return fmt.Errorf("链上没有记录 %s，不能把它设为 head", ev.Head)
		}
		s.head = ev.Head
		s.events = append(s.events, ev)

	default:
		return fmt.Errorf("未知的事件 %q", ev.Op)
	}
	return nil
}

// checkParent 保证这条记录确实接在当前 head 后面。
func (s *Session) checkParent(r Record) error {
	switch {
	case len(r.Parents) > 1:
		return fmt.Errorf("记录 %s 有 %d 个父节点：合并没有实现，不要假装它能用", r.ID, len(r.Parents))
	case s.head == "" && len(r.Parents) != 0:
		return fmt.Errorf("空线程的第一条记录不该有父节点，%s 却写着 %v", r.ID, r.Parents)
	case s.head != "" && len(r.Parents) != 1:
		return fmt.Errorf("记录 %s 必须接在当前 head（%s）后面", r.ID, s.head)
	case s.head != "" && r.Parents[0] != s.head:
		return fmt.Errorf("记录 %s 写的是接在 %s 后面，但当前 head 是 %s；要接在别处先 Checkout",
			r.ID, r.Parents[0], s.head)
	}
	return nil
}
