package main

type session struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	StartedAt string `json:"startedAt"`
	Entries   int    `json:"entries"`
	Status    string `json:"status"`
}

type sessionEvent struct {
	Sequence  int      `json:"sequence"`
	At        string   `json:"at"`
	Kind      string   `json:"kind"`
	Actor     string   `json:"actor"`
	Message   string   `json:"message"`
	AtomIDs   []string `json:"atomIds"`
	SourceIDs []string `json:"sourceIds"`
}

type provenance struct {
	AtomID     string `json:"atomId"`
	Title      string `json:"title"`
	SourceID   string `json:"sourceId"`
	Path       string `json:"path"`
	Lines      string `json:"lines"`
	Digest     string `json:"digest"`
	Transform  string `json:"transform"`
	Confidence string `json:"confidence"`
}

type briefResponse struct {
	Mode       string         `json:"mode"`
	DataKind   string         `json:"dataKind"`
	Sessions   []session      `json:"sessions"`
	Events     []sessionEvent `json:"events"`
	Provenance []provenance   `json:"provenance"`
	AppendOnly bool           `json:"appendOnly"`
}
