package mcpserver

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"reassay/compaction"
	"reassay/store"
	"reassay/world"
)

type Context struct {
	Session      string           `json:"session"`
	Task         string           `json:"task"`
	Chain        ChainView        `json:"chain"`
	Changed      []Change         `json:"changed,omitempty"`
	Reads        []ReadView       `json:"reads,omitempty"`
	Todo         []store.TodoItem `json:"todo,omitempty"`
	Text         string           `json:"text"`
	Bytes        int              `json:"bytes"`
	Budget       int              `json:"budget"`
	DroppedReads int              `json:"dropped_reads,omitempty"`
	Truncated    bool             `json:"truncated,omitempty"`
}

type ChainView struct {
	Head int64  `json:"head"`
	Hash string `json:"hash,omitempty"`
}

type Change struct {
	Path string `json:"path"`
	Seq  int64  `json:"seq"`
	Cmd  string `json:"cmd,omitempty"`
}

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
	defaultBudget = 8000
	maxReads      = 40
	maxChanges    = 20
)

func (s *Server) Derive(session *store.Session, budget int) (*Context, error) {
	return s.DeriveWith(session, budget, "")
}

func (s *Server) DeriveWith(session *store.Session, budget int, prefix string) (*Context, error) {
	if budget <= 0 {
		budget = defaultBudget
	}
	head, hash, err := s.chainHead()
	if err != nil {
		return nil, err
	}
	boundary := compaction.Latest(session.Events)
	view := session
	if boundary.Seq > 0 {
		trimmed := *session
		trimmed.Events = compaction.Tail(session.Events, &boundary)
		view = &trimmed
	}
	context := &Context{
		Session: session.ID(),
		Task:    task(view),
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

	if items, ok := view.LastTodo(); ok {
		context.Todo = items
	}

	reads := s.reads(view)
	context.Reads = reads

	context.Text, context.DroppedReads, context.Truncated = render(context, reads, budget, prefix, boundary.Summary)
	context.Bytes = len(context.Text)
	return context, nil
}

func (s *Server) chainHead() (int64, string, error) {
	head, err := s.chain.Head()
	if err != nil {
		return 0, "", fmt.Errorf("mcpserver: 读链头失败：%w", err)
	}
	hash, ok, err := s.chain.HeadHash()
	if err != nil {
		return 0, "", fmt.Errorf("mcpserver: 读链头哈希失败：%w", err)
	}
	if !ok {
		return head, "", nil
	}
	return head, hash, nil
}

func task(session *store.Session) string {
	for index := len(session.Events) - 1; index >= 0; index-- {
		event := session.Events[index]
		if event.Role == "user" && strings.TrimSpace(event.Content) != "" {
			return strings.TrimSpace(event.Content)
		}
	}
	return ""
}

func (s *Server) changes() ([]Change, error) {
	records, err := s.chain.Records()
	if err != nil {
		return nil, fmt.Errorf("mcpserver: 读链失败：%w", err)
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
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].Seq > changes[j].Seq })
	if len(changes) > maxChanges {
		changes = changes[:maxChanges]
	}
	return changes, nil
}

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
	for i, j := 0, len(reads)-1; i < j; i, j = i+1, j-1 {
		reads[i], reads[j] = reads[j], reads[i]
	}
	if len(reads) > maxReads {
		reads = reads[:maxReads]
	}
	return reads
}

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

func render(context *Context, reads []ReadView, budget int, prefix string, summary string) (text string, dropped int, truncated bool) {
	keep := len(reads)
	build := func() string {
		var b strings.Builder
		if strings.TrimSpace(summary) != "" {
			b.WriteString("# 早前摘要\n")
			b.WriteString(strings.TrimSpace(summary))
			b.WriteString("\n\n")
		}
		if strings.TrimSpace(prefix) != "" {
			b.WriteString(strings.TrimSpace(prefix))
			b.WriteString("\n\n")
		}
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
		runes := []rune(text)
		if len(runes) > budget {
			text = string(runes[:budget]) + "\n…（上下文被预算截断）"
		}
		truncated = true
	}
	return text, dropped, truncated
}

func short(hash string) string {
	if len(hash) <= 8 {
		return hash
	}
	return hash[:8]
}

func oneLine(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", " ")
	cmd = strings.ReplaceAll(cmd, "\t", " ")
	if len([]rune(cmd)) > 80 {
		return string([]rune(cmd)[:80]) + "…"
	}
	return cmd
}
