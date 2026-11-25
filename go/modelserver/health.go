package modelserver

import "net/http"

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "/v1/health accepts GET only")
		return
	}
	total, err := s.usage.count()
	if err != nil {
		writeServiceError(w, wrapFail(errInternal, err, "failed to read usage ledger"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "seats": s.seats,
		"in_use": s.flights.seatsInUse(), "running": s.flights.running(),
		"requests": total,
	})
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	lines, err := s.usage.tail(20)
	if err != nil {
		writeServiceError(w, wrapFail(errInternal, err, "failed to read usage ledger"))
		return
	}
	total, err := s.usage.count()
	if err != nil {
		writeServiceError(w, wrapFail(errInternal, err, "failed to read usage ledger"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": total, "recent": lines})
}
