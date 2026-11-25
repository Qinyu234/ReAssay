package main

type treeEntry struct {
	Path  string `json:"path"`
	Type  string `json:"type"`
	Bytes int64  `json:"bytes,omitempty"`
}

type recoveryPoint struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	At         string `json:"at"`
	Files      int    `json:"files"`
	Added      int    `json:"added"`
	Removed    int    `json:"removed"`
	Reversible bool   `json:"reversible"`
}

type workspaceResponse struct {
	Root           string          `json:"root"`
	Name           string          `json:"name"`
	Mode           string          `json:"mode"`
	DataKind       string          `json:"dataKind"`
	Tree           []treeEntry     `json:"tree"`
	ActivePath     string          `json:"activePath"`
	Warning        string          `json:"warning,omitempty"`
	RecoveryPoints []recoveryPoint `json:"recoveryPoints"`
}

type fileResponse struct {
	Path     string `json:"path"`
	Language string `json:"language"`
	Content  string `json:"content"`
	Bytes    int    `json:"bytes"`
	Mode     string `json:"mode"`
}
