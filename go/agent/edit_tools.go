package agent

import (
	"encoding/json"

	"reassay/llm"
)

func EditTool() llm.Tool {
	return llm.Tool{
		Name: "edit",
		Description: "Replace the single occurrence of old with new in a text file in the workspace. " +
			"old must occur exactly once: if it is absent or occurs more than once, nothing is written and an error is returned. " +
			"Paths are relative to the workspace root, with no cd: paths starting with a dot (.git, .env, .reassay), " +
			"absolute paths, drive letters and .. are rejected. " +
			"Each call is recorded in the reversible chain with its inverse. Returns 'edited <path>'.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {"type": "string", "description": "Workspace-relative path of the file to edit"},
				"old": {"type": "string", "description": "Exact text to replace; must occur exactly once"},
				"new": {"type": "string", "description": "Replacement text"}
			},
			"required": ["path", "old", "new"]
		}`),
	}
}

func TodoTool() llm.Tool {
	return llm.Tool{
		Name: "todo",
		Description: "Replace the whole todo list for this session. " +
			"items is the full list, not an increment: every call replaces the previous list and keeps the given order. " +
			"At most 50 items; content must be non-empty; status is pending, in_progress or done. " +
			"The list belongs to the session, not to the workspace: it is not undoable and creates no chain record. " +
			"Returns the rendered list, which is also shown to you again at the start of the next turn.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"items": {
					"type": "array",
					"description": "The full todo list; replaces the previous one",
					"items": {
						"type": "object",
						"properties": {
							"content": {"type": "string", "description": "What to do; must not be empty"},
							"status": {"type": "string", "enum": ["pending", "in_progress", "done"], "description": "Item status"}
						},
						"required": ["content", "status"]
					}
				}
			},
			"required": ["items"]
		}`),
	}
}

func Tools() []llm.Tool {
	return []llm.Tool{BashTool(), ReadTool(), WriteTool(), EditTool(), TodoTool()}
}
