package agent

import (
	"encoding/json"

	"reassay/llm"
)

func EditTool() llm.Tool {
	return llm.Tool{
		Name: "edit",
		Description: "Replace the single occurrence of old with new in a text file" +
			" in the workspace. " + ("old must occur exactly once: if it is absent or occurs more " +
			"than once, nothing is written and an error is returned. ") +
			("Paths are relative to the workspace root, with no cd: paths " + "starting with a dot (.git, .env, .reassay), ") +
			"absolute paths, drive letters and .. are rejected. " +
			("Each call is recorded in the reversible chain with its inver" + "se. Returns 'edited <path>'."),

		Parameters: json.
			RawMessage("{\n\t\t\t\"type\": \"object\",\n\t\t\t\"properties\": {\n\t\t\t\t\"path\": {\"type" +
				"\": \"string\", \"description\": \"Workspace-relative path of the " +
				"file to edit\"},\n\t\t\t\t\"old\": {\"type\": \"string\", \"description\":" +
				" \"Exact text to replace; must occur exactly once\"},\n\t\t\t\t\"new" +
				"\": {\"type\": \"string\", \"description\": \"Replacement text\"}\n\t\t\t" +
				"},\n\t\t\t\"required\": [\"path\", \"old\", \"new\"]\n\t\t}"),
	}
}

func TodoTool() llm.Tool {
	return llm.Tool{
		Name: "todo",
		Description: "Replace the whole todo list for this session. " +
			("items is the full list, not an increment: every call replace" +
				"s the previous list and keeps the given order. ") +
			("At most 50 items; content must be non-empty; status is pendi" +
				"ng, in_progress or done. ") +
			("The list belongs to the session, not to the workspace: it is" +
				" not undoable and creates no chain record. ") +
			("Returns the rendered list, which is also shown to you again " + "at the start of the next turn."),

		Parameters: json.
			RawMessage("{\n\t\t\t\"type\": \"object\",\n\t\t\t\"properties\": {\n\t\t\t\t\"items\": {\n\t\t\t" +
				"\t\t\"type\": \"array\",\n\t\t\t\t\t\"description\": \"The full todo list; " +
				"replaces the previous one\",\n\t\t\t\t\t\"items\": {\n\t\t\t\t\t\t\"type\": \"o" +
				"bject\",\n\t\t\t\t\t\t\"properties\": {\n\t\t\t\t\t\t\t\"content\": {\"type\": \"st" +
				"ring\", \"description\": \"What to do; must not be empty\"},\n\t\t\t\t" +
				"\t\t\t\"status\": {\"type\": \"string\", \"enum\": [\"pending\", \"in_prog" +
				"ress\", \"done\"], \"description\": \"Item status\"}\n\t\t\t\t\t\t},\n\t\t\t\t\t" +
				"\t\"required\": [\"content\", \"status\"]\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t},\n\t\t\t\"re" +
				"quired\": [\"items\"]\n\t\t}"),
	}
}

func Tools() []llm.Tool {
	return []llm.Tool{BashTool(), ReadTool(), WriteTool(), EditTool(), TodoTool()}
}
