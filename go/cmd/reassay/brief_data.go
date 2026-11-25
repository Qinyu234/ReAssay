package main

func sampleBrief() briefResponse {
	return briefResponse{
		Mode: "read-only", DataKind: "prototype", AppendOnly: true,
		Sessions: []session{
			{ID: "session-024", Name: "Recover import boundary", StartedAt: "2026-11-25T09:28:41Z", Entries: 6, Status: "review"},
			{ID: "session-023", Name: "Trace permission gate", StartedAt: "2026-11-24T16:12:09Z", Entries: 9, Status: "sealed"},
			{ID: "session-022", Name: "Baseline workspace", StartedAt: "2026-11-24T14:03:55Z", Entries: 4, Status: "sealed"},
		},
		Events: []sessionEvent{
			{Sequence: 1, At: "09:28:41", Kind: "session", Actor: "operator", Message: "Opened a reversible work session.", AtomIDs: []string{}, SourceIDs: []string{}},
			{Sequence: 2, At: "09:30:02", Kind: "source", Actor: "operator", Message: "Pinned the import graph and tool registry.", AtomIDs: []string{"atom.read.018"}, SourceIDs: []string{"src.018"}},
			{Sequence: 3, At: "09:34:17", Kind: "permission", Actor: "policy", Message: "Workspace writes require an explicit recovery point.", AtomIDs: []string{"atom.gate.007"}, SourceIDs: []string{"src.policy.002"}},
			{Sequence: 4, At: "09:36:04", Kind: "recovery", Actor: "operator", Message: "Captured R17 before narrowing tool calls.", AtomIDs: []string{"atom.point.017"}, SourceIDs: []string{"src.018", "src.019"}},
			{Sequence: 5, At: "09:39:28", Kind: "atom", Actor: "reassay", Message: "Proposed a bounded edit to the tool registry.", AtomIDs: []string{"atom.edit.021"}, SourceIDs: []string{"src.019"}},
			{Sequence: 6, At: "09:42:18", Kind: "recovery", Actor: "operator", Message: "Captured R18 with the import boundary repaired.", AtomIDs: []string{"atom.point.018", "atom.edit.021"}, SourceIDs: []string{"src.018", "src.019", "src.020"}},
		},
		Provenance: []provenance{
			{AtomID: "atom.read.018", Title: "Read tool registry", SourceID: "src.018", Path: "go/agent/tools.go", Lines: "1-84", Digest: "8f4a19c7e2d1", Transform: "read", Confidence: "exact"},
			{AtomID: "atom.gate.007", Title: "Check write authority", SourceID: "src.policy.002", Path: "assay/permissions", Lines: "policy-v1", Digest: "21bc77a09e61", Transform: "policy", Confidence: "exact"},
			{AtomID: "atom.edit.021", Title: "Narrow exported tool set", SourceID: "src.019", Path: "go/agent/tools.go", Lines: "86-132", Digest: "a64d0b83f112", Transform: "edit", Confidence: "derived"},
			{AtomID: "atom.point.018", Title: "Capture recovery point R18", SourceID: "src.020", Path: "world/snapshot", Lines: "R18", Digest: "c918ee40ab27", Transform: "snapshot", Confidence: "exact"},
		},
	}
}
