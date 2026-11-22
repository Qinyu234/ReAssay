package contextserver

// 推导：从会话、链和世界推出「模型到这一刻该看见什么」，写成一段文字。
//
// 三样东西，按可信程度排：链（真实发生过什么写）、会话（模型读过什么）、
// 世界（现在是什么样）。推导只读它们，不推断、不总结、不让模型看见它没读过的
// 文件内容——上下文里出现它没读过的东西，等于替它做了一个它不知道自己做了的
// 观察。

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"reassay/store"
	"reassay/world"
)

// Context 是一次推导的结果。Text 是给模型的，其余字段给界面和测试。
type Context struct {
	Session string           `json:"session"`
	Task    string           `json:"task"`
	Chain   ChainView        `json:"chain"`
	Changed []Change         `json:"changed,omitempty"`
	Reads   []ReadView       `json:"reads,omitempty"`
	Todo    []store.TodoItem `json:"todo,omitempty"`
	Text    string           `json:"text"`
	Bytes   int              `json:"bytes"`
	Budget  int              `json:"budget"`
	// DroppedReads 是因为预算被丢掉的读条目数。它必须报出来：悄悄丢，
	// 模型会以为自己看过。
	DroppedReads int `json:"dropped_reads,omitempty"`
	// Truncated 表示连目标都被截了。这时候上下文已经不是完整的一张图。
	Truncated bool `json:"truncated,omitempty"`
}

// ChainView 是指令链的头。
type ChainView struct {
	Head int64  `json:"head"`
	Hash string `json:"hash,omitempty"`
}

// Change 是一个被改过的路径，带它在链上的位置。
type Change struct {
	Path string `json:"path"`
	Seq  int64  `json:"seq"`
	Cmd  string `json:"cmd,omitempty"`
}

// ReadView 是一条读。Stale 表示世界现在的版本和读到的那一版不同——
// 模型手里的是旧内容，要重读。
type ReadView struct {
	Path    string `json:"path"`
	Digest  string `json:"digest"`
	Digest8 string `json:"digest8"`
	At      string `json:"at,omitempty"`
	Via     string `json:"via,omitempty"`
	Lines   int    `json:"lines,omitempty"`
	Times   int    `json:"times,omitempty"`
	Stale   bool   `json:"stale,omitempty"`
}

const (
	// defaultBudget 是一次推导的默认字节预算。8000 字节大约是 2k token：
	// 上下文不是越多越好，塞满会把「目标」挤到看不见的地方。
	defaultBudget = 8000
	// maxReads / maxChanges 是推导里最多列几条。超出的部分不是丢掉，
	// 是「更早的」——按时间倒序取前面的。
	maxReads   = 40
	maxChanges = 20
)

// Derive 从会话、链和世界推导一次上下文。budget <= 0 用默认值。
//
// 它只读，不写会话、不写链：上下文不是一次变更，也没有自己的文档。
func (s *Server) Derive(session *store.Session, budget int) (*Context, error) {
	if budget <= 0 {
		budget = defaultBudget
	}
	head, hash, err := s.chainHead()
	if err != nil {
		return nil, err
	}
	context := &Context{
		Session: session.ID(),
		Task:    task(session),
		Chain:   ChainView{Head: head, Hash: hash},
		Budget:  budget,
	}
	if context.Task == "" {
		context.Task = "（这个会话还没有用户消息）"
	}

	changes, err := s.changes()
	if err != nil {
		return nil, err
	}
	context.Changed = changes

	if items, ok := session.LastTodo(); ok {
		context.Todo = items
	}

	// 读按时间倒序、同一路径只留最新一版；次数单独记，因为「读了几遍」
	// 说明模型在哪里反复确认。
	reads := s.reads(session)
	context.Reads = reads

	context.Text, context.DroppedReads, context.Truncated = render(context, reads, budget)
	context.Bytes = len(context.Text)
	return context, nil
}

// chainHead 返回链号与头部哈希。
func (s *Server) chainHead() (int64, string, error) {
	head, err := s.chain.Head()
	if err != nil {
		return 0, "", fmt.Errorf("contextserver: 读链头失败：%w", err)
	}
	hash, ok, err := s.chain.HeadHash()
	if err != nil {
		return 0, "", fmt.Errorf("contextserver: 读链头哈希失败：%w", err)
	}
	if !ok {
		return head, "", nil
	}
	return head, hash, nil
}

// task 是这个会话最近一条用户消息。没有就是空串。
func task(session *store.Session) string {
	for index := len(session.Events) - 1; index >= 0; index-- {
		event := session.Events[index]
		if event.Role == "user" && strings.TrimSpace(event.Content) != "" {
			return strings.TrimSpace(event.Content)
		}
	}
	return ""
}

// changes 是链尾之后每个被改过的路径（最新的在前）。
//
// 只取尾巴：推导不是审计，模型要知道「刚发生了什么」，不需要三个月前的。
func (s *Server) changes() ([]Change, error) {
	records, err := s.chain.Records()
	if err != nil {
		return nil, fmt.Errorf("contextserver: 读链失败：%w", err)
	}
	const tail = 200
	if len(records) > tail {
		records = records[len(records)-tail:]
	}
	latest := map[string]Change{}
	order := make([]string, 0, len(records))
	for _, record := range records {
		for _, path := range record.Paths() {
			if _, ok := latest[path]; !ok {
				order = append(order, path)
			}
			latest[path] = Change{Path: path, Seq: record.Seq, Cmd: record.Cmd}
		}
	}
	changes := make([]Change, 0, len(order))
	for _, path := range order {
		changes = append(changes, latest[path])
	}
	// 按链号倒序：最近的改动在最前面，模型从上往下读。
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].Seq > changes[j].Seq })
	if len(changes) > maxChanges {
		changes = changes[:maxChanges]
	}
	return changes, nil
}

// reads 把会话里的读记录收成「每个路径一条」，并标出世界现在是否已经变了。
func (s *Server) reads(session *store.Session) []ReadView {
	seen := map[string]*ReadView{}
	order := make([]string, 0, 8)
	for _, event := range session.Events {
		if event.Type != "read" || event.Read == nil {
			continue
		}
		ref := *event.Read
		view, ok := seen[ref.Path]
		if !ok {
			view = &ReadView{Path: ref.Path, Times: 0}
			seen[ref.Path] = view
			order = append(order, ref.Path)
		}
		view.Digest = ref.Digest
		view.Via = ref.Via
		view.Lines = ref.Lines
		view.Times++
		if event.Time > 0 {
			view.At = time.UnixMilli(event.Time).Format("15:04:05")
		}
		// 目录没有摘要，永远不算「变了」。
		if ref.Dir {
			continue
		}
		if len(view.Digest) >= 8 {
			view.Digest8 = view.Digest[:8]
		}
	}
	reads := make([]ReadView, 0, len(order))
	for _, path := range order {
		view := seen[path]
		view.Stale = s.stale(*view)
		reads = append(reads, *view)
	}
	// 最近读过的排前面：越靠后越可能是很久以前、已经不相关的。
	for i, j := 0, len(reads)-1; i < j; i, j = i+1, j-1 {
		reads[i], reads[j] = reads[j], reads[i]
	}
	if len(reads) > maxReads {
		reads = reads[:maxReads]
	}
	return reads
}

// stale 检查读到的那一版还是不是现在的版本。读不到（文件被删了）也算变了。
func (s *Server) stale(view ReadView) bool {
	if view.Digest == "" {
		return false
	}
	content, err := s.world.ReadBytes(view.Path)
	if err != nil {
		return true
	}
	return world.DigestOf(content) != view.Digest
}

// render 把上下文拼成文字，并按预算裁剪。
//
// 裁剪顺序是有讲究的：先丢最老的读，再丢最老的改动，最后才动目标。目标被
// 截掉的那一刻，这份上下文已经不能用来干活了，所以 Truncated 要报出去。
func render(context *Context, reads []ReadView, budget int) (text string, dropped int, truncated bool) {
	keep := len(reads)
	build := func() string {
		var b strings.Builder
		b.WriteString("你在一个可逆的世界里工作：每一次写都留下逆元、可以撤销；读不改变任何东西。\n")
		b.WriteString("下面是到这一刻为止已经发生的事。\n\n")
		b.WriteString("# 目标\n")
		b.WriteString(context.Task)
		b.WriteString("\n\n# 世界\n")
		fmt.Fprintf(&b, "链 head #%d", context.Chain.Head)
		if context.Chain.Hash != "" {
			fmt.Fprintf(&b, "（%s）", short(context.Chain.Hash))
		}
		fmt.Fprintf(&b, "；改过 %d 个路径，读过 %d 个路径。\n", len(context.Changed), len(reads))
		if len(context.Changed) > 0 {
			b.WriteString("\n# 改过（最近的在前）\n")
			for _, change := range context.Changed {
				fmt.Fprintf(&b, "- %s（链 #%d", change.Path, change.Seq)
				if change.Cmd != "" {
					fmt.Fprintf(&b, "，%s", oneLine(change.Cmd))
				}
				b.WriteString("）\n")
			}
		}
		if keep > 0 {
			b.WriteString("\n# 读过（不必再读，除非要看最新一版；标了（已变）的说明世界已经变了）\n")
			for _, read := range reads[:keep] {
				fmt.Fprintf(&b, "- %s", read.Path)
				if read.Digest8 != "" {
					fmt.Fprintf(&b, " @ %s", read.Digest8)
				}
				if read.At != "" {
					fmt.Fprintf(&b, "（%s", read.At)
					if read.Times > 1 {
						fmt.Fprintf(&b, "，读过 %d 次", read.Times)
					}
					b.WriteString("）")
				}
				if read.Stale {
					b.WriteString(" [已变]")
				}
				b.WriteString("\n")
			}
		}
		if len(context.Todo) > 0 {
			b.WriteString("\n# 待办\n")
			b.WriteString(store.RenderTodo(context.Todo))
		}
		return b.String()
	}

	text = build()
	for len(text) > budget && keep > 0 {
		keep--
		dropped++
		text = build()
	}
	if len(text) > budget {
		// 读全丢了还不够：截目标。留一点余量，别把最后一个字劈成半个 rune。
		runes := []rune(text)
		if len(runes) > budget {
			text = string(runes[:budget]) + "\n…（上下文被预算截断）"
		}
		truncated = true
	}
	return text, dropped, truncated
}

// short 取哈希前 8 位：给人看的位置够用，又不至于把整行撑长。
func short(hash string) string {
	if len(hash) <= 8 {
		return hash
	}
	return hash[:8]
}

// oneLine 把一条命令压成一行：推导出的文字是给人读的，换行会把列表结构弄乱。
func oneLine(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", " ")
	cmd = strings.ReplaceAll(cmd, "\t", " ")
	if len([]rune(cmd)) > 80 {
		return string([]rune(cmd)[:80]) + "…"
	}
	return cmd
}
