package modelserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func sdkNow() time.Time { return time.Now() }

func sdkSince(start time.Time) time.Duration { return time.Since(start) }

func (s *Server) emit(w http.ResponseWriter, req ChatRequest, response ChatResponse, deltas []string) {
	if !req.Stream {
		writeJSON(w, http.StatusOK, response)
		return
	}
	writeStreamHeader(w)
	flusher, _ := w.(http.Flusher)
	if len(deltas) == 0 && response.Text != "" {
		deltas = []string{response.Text}
	}
	for _, delta := range deltas {
		writeEvent(w, map[string]any{"delta": delta})
	}
	writeEvent(w, map[string]any{"done": true, "response": response})
	if flusher != nil {
		flusher.Flush()
	}
}

func writeStreamHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
}

func writeEvent(w http.ResponseWriter, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", raw)
}
