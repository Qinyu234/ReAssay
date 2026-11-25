package mcpserver

import (
	"fmt"
	"sort"
	"strings"
	"time"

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
	context := &Context{
		Session: session.ID(), Task: task(session),
		Chain: ChainView{Head: head, Hash: hash}, Budget: budget,
	}
	if context.Task == "" {
		context.Task = "(this session has no user messages yet)"
	}
	changes, err := s.changes()
	if err != nil {
		return nil, err
	}
	context.Changed = changes
	if items, ok := session.LastTodo(); ok {
		context.Todo = items
	}
	reads := s.reads(session)
	context.Reads = reads
	context.Text, context.DroppedReads, context.Truncated = render(context, reads, budget, prefix, "")
	context.Bytes = len(context.Text)
	return context, nil
}

func (s *Server) chainHead() (int64, string, error) {
	head, err := s.chain.Head()
	if err != nil {
		return 0, "", fmt.Errorf("mcpserver: failed to read chain head: %w", err)
	}
	hash, ok, err := s.chain.HeadHash()
	if err != nil {
		return 0, "", fmt.Errorf("mcpserver: failed to read chain head hash: %w", err)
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
		return nil, fmt.Errorf("mcpserver: failed to read chain: %w", err)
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
