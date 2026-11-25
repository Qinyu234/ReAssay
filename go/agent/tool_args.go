package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

type readArgs struct {
	Path   string `json:"path"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

type writeArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type editArgs struct {
	Path string `json:"path"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

type todoArgs struct {
	Items []TodoItem `json:"items"`
}

func parseRead(raw string) (path string, offset, limit int, err error) {
	var args readArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", 0, 0, err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", 0, 0, fmt.Errorf("path is empty")
	}
	return args.Path, args.Offset, args.Limit, nil
}

func parseWrite(raw string) (path, content string, err error) {
	var args writeArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", "", fmt.Errorf("path is empty")
	}
	return args.Path, args.Content, nil
}

func parseEdit(raw string) (path, old, new string, err error) {
	var args editArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", "", "", fmt.Errorf("path is empty")
	}
	return args.Path, args.Old, args.New, nil
}

func parseTodo(raw string) ([]TodoItem, error) {
	var args todoArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return nil, err
	}
	return args.Items, nil
}
