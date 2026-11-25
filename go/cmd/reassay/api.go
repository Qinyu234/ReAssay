package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const maxFileBytes = 1024 * 1024

type apiHandler struct {
	root   string
	static http.Handler
}

func NewHandler(root string, static http.Handler) (http.Handler, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("root is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("root: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("root: %w", err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, fmt.Errorf("root: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("root is not a directory")
	}
	if static == nil {
		static = http.NotFoundHandler()
	}
	return &apiHandler{root: resolved, static: static}, nil
}
