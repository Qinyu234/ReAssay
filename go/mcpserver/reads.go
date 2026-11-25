package mcpserver

import (
	"time"

	"reassay/store"
	"reassay/world"
)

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
