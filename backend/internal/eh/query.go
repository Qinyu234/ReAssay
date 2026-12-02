package eh

// TxLogRow is the api_contract.md §1.2 history row shape.
//
// It mirrors the tx_log columns the UI sees; the columns api_contract.md does
// not expose (forward_ops_json, read_set_json, ...) are deliberately absent so
// a caller cannot accidentally surface them.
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

// Key returns the row's total sort key.
func (r TxLogRow) Key() Key {
	return Key{Hlc: Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}, TxSeq: r.TxSeq}
}

// Row matches the api_contract filter on is_reversible and writer_principal.
func (r TxLogRow) Matches(f QueryFilter) bool {
	if f.IsReversible != nil && r.IsReversible != *f.IsReversible {
		return false
	}
	if f.WriterPrincipal != "" && r.WriterPrincipal != f.WriterPrincipal {
		return false
	}
	return true
}

// QueryFilter is the optional filter of eh.query.
type QueryFilter struct {
	// IsReversible restricts to reversible (true) or irreversible (false)
	// commits. nil means both.
	IsReversible *bool
	// WriterPrincipal restricts to one writer; "" means any.
	WriterPrincipal string
}

// QueryRequest is one eh.query call.
type QueryRequest struct {
	// BranchID, when set, restricts to that branch (scope "branch").
	BranchID string
	// From is the inclusive lower bound; the zero Hlc means unbounded.
	From Hlc
	// To is the EXCLUSIVE upper bound (half-open [from, to)), per
	// api_contract.md §1. From == To means unbounded, because the zero
	// timestamp is the natural "no bound" sentinel and equality is the only
	// way to express it.
	To     Hlc
	Filter QueryFilter
	// Cursor is an opaque token from a previous page (eh checksum cursor).
	Cursor string
	// After, when set, is the exclusive lower bound from a gateway wire cursor;
	// it takes precedence over Cursor.
	After *Key
	// Limit is the requested page size; 0 selects DefaultPageSize.
	Limit int
}

// QueryResult is one eh.query page.
type QueryResult struct {
	Items      []TxLogRow `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
	HasMore    bool       `json:"has_more"`
}

// SortRows returns a copy of rows ordered by (hlc_wall_ms, hlc_counter,
// tx_seq).
//
// The input is never mutated: rows come from a query result the caller may
// still hold, and reordering someone else's slice is exactly the kind of
// aliasing bug that makes history views disagree with each other.
func SortRows(rows []TxLogRow) []TxLogRow {
	out := append([]TxLogRow(nil), rows...)
	sortSlice(out, func(a, b TxLogRow) bool { return a.Key().Before(b.Key()) })
	return out
}

// inRange reports whether r falls inside the half-open [from, to) window.
//
// Unbounded is expressed by a zero Hlc on either side. That is sound because
// the HLC is monotonic from process start and a real commit never carries
// (0, 0): hlc.Now always produces a wall clock from the OS clock.
func inRange(r TxLogRow, from, to Hlc) bool {
	if !from.IsZero() && r.Key().Hlc.Compare(from) < 0 {
		return false
	}
	if !to.IsZero() && r.Key().Hlc.Compare(to) >= 0 {
		return false
	}
	return true
}

// IsZero reports whether h is the unbounded sentinel.
func (h Hlc) IsZero() bool { return h.WallMs == 0 && h.Counter == 0 }

// Validate checks the request and returns the resolved page size.
func (r QueryRequest) Validate() (int, error) {
	if !r.To.IsZero() && !r.From.IsZero() && r.To.Compare(r.From) < 0 {
		return 0, ErrBadTimeRange
	}
	return NormalizePageSize(r.Limit)
}

// Query pages through history rows.
//
// Contract (api_contract.md §1 "Pagination convention"):
//   - keyset, never offset: the cursor is the last returned key,
//   - no skips and no duplicates across pages, even when rows share an HLC,
//   - items ≤ limit ≤ MaxPageSize,
//   - has_more is true exactly when at least one further row exists,
//   - next_cursor is non-empty exactly when has_more is true.
//
// Rows are ordered before filtering so the page boundary is a total-order
// cut; filtering after ordering is what keeps the cursor meaningful.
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
			// One more eligible row exists: the page is not the last.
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
