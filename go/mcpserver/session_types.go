package mcpserver

import "reassay/store"

type sessionSummary struct {
	ID        string `json:"id"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
	Events    int    `json:"events"`
}

type sessionView struct {
	ID        string        `json:"id"`
	Project   string        `json:"project"`
	Cwd       string        `json:"cwd"`
	Provider  string        `json:"provider"`
	Model     string        `json:"model"`
	CreatedAt int64         `json:"created_at"`
	Events    []store.Event `json:"events"`
}

type createSessionRequest struct {
	Cwd      string `json:"cwd"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}
