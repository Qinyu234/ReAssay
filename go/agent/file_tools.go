package agent

import (
	"encoding/json"

	"reassay/llm"
)

func ReadTool() llm.Tool {
	return llm.Tool{
		Name: "read",
		Description: "Read a text file from the workspace and return it with line " +
			"numbers as '<line>\\t<text>'. " +
			("Paths are relative to the workspace root, with no cd: paths " + "starting with a dot (.git, .env, .reassay), ") +
			"absolute paths, drive letters and .. are rejected. " +
			("offset is the first line (1-based, default 1); limit default" +
				"s to 2000 lines and is capped at 2000. ") +
			("At most 100KB is returned per call; a truncation note is app" + "ended when the file is longer. ") +
			"Reading changes nothing and is not recorded in the reversible chain.",
		Parameters: json.
			RawMessage("{\n\t\t\t\"type\": \"object\",\n\t\t\t\"properties\": {\n\t\t\t\t\"path\": {\"type" +
				"\": \"string\", \"description\": \"Workspace-relative path of the " +
				"file to read\"},\n\t\t\t\t\"offset\": {\"type\": \"integer\", \"descripti" +
				"on\": \"First line to return, 1-based (default 1)\"},\n\t\t\t\t\"limi" +
				"t\": {\"type\": \"integer\", \"description\": \"Maximum number of li" +
				"nes (default 2000, max 2000)\"}\n\t\t\t},\n\t\t\t\"required\": [\"path\"]" + "\n\t\t}"),
	}
}

func WriteTool() llm.Tool {
	return llm.Tool{
		Name: "write",
		Description: "Write a whole text file in the workspace, replacing it or creating it. " +
			("Content is written exactly as given: no newline is added and" + " nothing is escaped. ") +
			"Missing parent directories are created. " +
			("Paths are relative to the workspace root, with no cd: paths " + "starting with a dot (.git, .env, .reassay), ") +
			"absolute paths, drive letters and .. are rejected. " +
			("Each call is recorded in the reversible chain with its inver" +
				"se: undo restores the old bytes, ") +
			("or removes the file if it was newly created. Returns 'wrote " + "<n> bytes to <path>'."),

		Parameters: json.
			RawMessage("{\n\t\t\t\"type\": \"object\",\n\t\t\t\"properties\": {\n\t\t\t\t\"path\": {\"type" +
				"\": \"string\", \"description\": \"Workspace-relative path of the " +
				"file to write\"},\n\t\t\t\t\"content\": {\"type\": \"string\", \"descript" +
				"ion\": \"Exact file content; written as-is\"}\n\t\t\t},\n\t\t\t\"require" + "d\": [\"path\", \"content\"]\n\t\t}"),
	}
}
