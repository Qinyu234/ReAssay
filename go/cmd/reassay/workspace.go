package main

import (
	"net/http"
	"path/filepath"
)

func (h *apiHandler) workspace(w http.ResponseWriter, r *http.Request) {
	entries, warning := snapshot(h.root)
	if entries == nil {
		writeError(w, http.StatusInternalServerError, "could not read workspace")
		return
	}
	writeJSON(w, r, http.StatusOK, workspaceResponse{
		Root:       filepath.ToSlash(h.root),
		Name:       filepath.Base(h.root),
		Mode:       "read-only",
		DataKind:   "prototype",
		Tree:       entries,
		ActivePath: preferredFile(entries),
		Warning:    warning,
		RecoveryPoints: []recoveryPoint{
			{ID: "R18", Title: "Import boundary repaired", At: "2026-11-25T09:42:18Z", Files: 3, Added: 24, Removed: 7, Reversible: true},
			{ID: "R17", Title: "Tool calls narrowed", At: "2026-11-25T09:36:04Z", Files: 2, Added: 11, Removed: 5, Reversible: true},
			{ID: "R16", Title: "Workspace baseline", At: "2026-11-25T09:28:41Z", Files: 1, Added: 0, Removed: 0, Reversible: true},
		},
	})
}
