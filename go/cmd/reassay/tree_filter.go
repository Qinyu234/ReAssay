package main

func ignoredDirectory(name string) bool {
	switch name {
	case ".git", ".reassay", ".tmp", ".scratch", "node_modules", "vendor", "dist", "build", "__pycache__":
		return true
	default:
		return false
	}
}

func preferredFile(entries []treeEntry) string {
	files := make(map[string]bool)
	for _, entry := range entries {
		if entry.Type == "file" {
			files[entry.Path] = true
		}
	}
	for _, preferred := range []string{"LICENSE", "README.md", "README_zh.md", "go.mod", "package.json"} {
		if files[preferred] {
			return preferred
		}
	}
	for _, entry := range entries {
		if entry.Type == "file" {
			return entry.Path
		}
	}
	return ""
}
