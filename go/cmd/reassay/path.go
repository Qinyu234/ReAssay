package main

import (
	"errors"
	"path/filepath"
	"strings"
)

func (h *apiHandler) safePath(raw string) (string, error) {
	relative := filepath.Clean(filepath.FromSlash(raw))
	if raw == "" || filepath.IsAbs(relative) || filepath.VolumeName(relative) != "" || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errors.New("path must stay inside the workspace")
	}
	target, err := filepath.EvalSymlinks(filepath.Join(h.root, relative))
	if err != nil {
		return "", errors.New("file not found")
	}
	check, err := filepath.Rel(h.root, target)
	if err != nil || check == ".." || strings.HasPrefix(check, ".."+string(filepath.Separator)) || filepath.IsAbs(check) {
		return "", errors.New("path must stay inside the workspace")
	}
	return target, nil
}
