package history

type TxLogRow struct {
	TxSeq            int64    `json:"tx_seq"`
	BranchID         string   `json:"branch_id"`
	HlcWallMs        int64    `json:"hlc_wall_ms"`
	HlcCounter       uint32   `json:"hlc_counter"`
	BaseSnapID       string   `json:"base_snap_id"`
	NewSnapID        string   `json:"new_snap_id"`
	WriterPrincipal  string   `json:"writer_principal"`
	IsReversible     bool     `json:"is_reversible"`
	ChangedPathCount int      `json:"changed_path_count"`
	InvocationIDs    []string `json:"invocation_ids"`
}

func (r TxLogRow) Key() Key {
	return Key{Hlc: Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}, TxSeq: r.TxSeq}
}

func (r TxLogRow) Matches(f QueryFilter) bool {
	if f.IsReversible != nil && r.IsReversible != *f.IsReversible {
		return false
	}
	if f.WriterPrincipal != "" && r.WriterPrincipal != f.WriterPrincipal {
		return false
	}
	return true
}

type QueryFilter struct {
	IsReversible *bool

	WriterPrincipal string
}

type QueryRequest struct {
	BranchID string

	From Hlc

	To     Hlc
	Filter QueryFilter

	Cursor string

	After *Key

	Limit int
}

type QueryResult struct {
	Items      []TxLogRow `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
	HasMore    bool       `json:"has_more"`
}

func SortRows(rows []TxLogRow) []TxLogRow {
	out := append([]TxLogRow(nil), rows...)
	sortSlice(out, func(a, b TxLogRow) bool { return a.Key().Before(b.Key()) })
	return out
}

func inRange(r TxLogRow, from, to Hlc) bool {
	if !from.IsZero() && r.Key().Hlc.Compare(from) < 0 {
		return false
	}
	if !to.IsZero() && r.Key().Hlc.Compare(to) >= 0 {
		return false
	}
	return true
}

func (h Hlc) IsZero() bool { return h.WallMs == 0 && h.Counter == 0 }

func (r QueryRequest) Validate() (int, error) {
	if !r.To.IsZero() && !r.From.IsZero() && r.To.Compare(r.From) < 0 {
		return 0, ErrBadTimeRange
	}
	return NormalizePageSize(r.Limit)
}

func Query(rows []TxLogRow, req QueryRequest) (QueryResult, error) {
	limit, err := req.Validate()
	if err != nil {
		return QueryResult{}, err
	}

	var after *Key
	if req.After != nil {
		after = req.After
	} else if req.Cursor != "" {
		k, err := DecodeCursor(req.Cursor)
		if err != nil {
			return QueryResult{}, err
		}
		after = &k
	}

	ordered := SortRows(rows)
	items := make([]TxLogRow, 0, limit)
	hasMore := false

	for _, r := range ordered {
		if req.BranchID != "" && r.BranchID != req.BranchID {
			continue
		}
		if !inRange(r, req.From, req.To) || !r.Matches(req.Filter) {
			continue
		}
		if after != nil && r.Key().Compare(*after) <= 0 {
			continue
		}
		if len(items) == limit {

			hasMore = true
			break
		}
		items = append(items, r)
	}

	res := QueryResult{Items: items, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		res.NextCursor = EncodeCursor(items[len(items)-1].Key())
	}
	return res, nil
}
