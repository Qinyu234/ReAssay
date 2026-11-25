package main

import (
	"net/http"
	"os"
	"path/filepath"
)

func (h *apiHandler) file(w http.ResponseWriter, r *http.Request) {
	rawPath := r.URL.Query().Get("path")
	if rawPath == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	path, err := h.safePath(rawPath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	if !info.Mode().IsRegular() {
		writeError(w, http.StatusBadRequest, "path is not a regular file")
		return
	}
	if info.Size() > maxFileBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "file is larger than the 1 MiB preview limit")
		return
	}
	content, err := os.ReadFile(path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read file")
		return
	}
	relative, err := filepath.Rel(h.root, path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not resolve file")
		return
	}
	writeJSON(w, r, http.StatusOK, fileResponse{
		Path: filepath.ToSlash(relative), Language: language(filepath.Ext(path)),
		Content: string(content), Bytes: len(content), Mode: "read-only",
	})
}
