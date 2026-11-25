package modelserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"reassay/localtoken"
)

type catalogRequest struct {
	Configuration *ConfigurationRef `json:"configuration"`
	Tools         []Tool            `json:"tools"`
}

type catalogResponse struct {
	Configuration *ConfigurationBinding `json:"configuration"`
	Tools         []Tool                `json:"tools"`
	Unavailable   []string              `json:"unavailable"`
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "/v1/catalog accepts POST only")
		return
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "Authorization: Bearer <token> is required; the token is in the token file in the state directory")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read request body: "+err.Error())
		return
	}
	if len(raw) > maxBody {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body exceeds %d bytes; this is not a normal call", maxBody))
		return
	}
	var req catalogRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, "request body is not valid JSON: "+err.Error())
		return
	}
	if req.Configuration == nil {
		writeError(w, http.StatusBadRequest, "missing configuration: the catalog only lists tools bound by the configuration")
		return
	}
	revision, binding, err := s.resolveConfiguration(req.Configuration)
	if err != nil {
		writeBindingError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, catalogResponse{
		Configuration: binding,
		Tools:         selectTools(req.Tools, revision),
		Unavailable:   unavailableTools(req.Tools, revision),
	})
}
