package workspace

import (
	"strconv"
	"strings"
)

func unquoteWorkspace(value string) string {
	if len(value) >= 2 {
		first := value[0]
		last := value[len(value)-1]
		if (first == '\'' || first == '"') && first == last {
			return value[1 : len(value)-1]
		}
	}
	return value
}

func parseWorkspaceAlias(raw string, line int) (Command, bool, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return Command{}, false, nil
	}
	switch fields[0] {
	case "pwd":
		if len(fields) != 1 {
			return Command{}, false, parseErr(line, 1, "pwd takes no arguments")
		}
		return Command{Name: "ls", Line: line, Raw: raw}, true, nil
	case "cd":
		if len(fields) != 2 {
			return Command{}, false, parseErr(line, 1, "cd requires one path")
		}
		path, err := pathArg(token{value: unquoteWorkspace(fields[1]), column: 4}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "ls", Line: line, Raw: raw, Path: path}, true, nil
	case "touch":
		if len(fields) != 2 {
			return Command{}, false, parseErr(line, 1, "touch requires one path")
		}
		path, err := pathArg(token{value: unquoteWorkspace(fields[1]), column: 7}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "write", Line: line, Raw: raw, Path: path}, true, nil
	case "head":
		if len(fields) != 4 || fields[1] != "-n" || !isWorkspaceInteger(fields[2]) {
			return Command{}, false, parseErr(line, 1, "head requires -n N and a path")
		}
		path, err := pathArg(token{value: unquoteWorkspace(fields[3]), column: 11}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "cat", Line: line, Raw: raw, Path: path}, true, nil
	case "echo":
		return parseWorkspaceEcho(raw, line)
	case "tee":
		path, text, err := workspaceTextArgs(raw, fields, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "write", Line: line, Raw: raw, Path: path, Text: text}, true, nil
	case "sed":
		return parseWorkspaceSed(raw, fields, line)
	case "truncate":
		if len(fields) != 4 || fields[1] != "-s" || !isWorkspaceInteger(fields[2]) {
			return Command{}, true, parseErr(line, 1, "truncate requires -s N and a path")
		}
		size, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || size < 0 {
			return Command{}, true, parseErr(line, 1, "truncate size must be nonnegative")
		}
		path, err := pathArg(token{value: unquoteWorkspace(fields[3]), column: 12}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "write", Line: line, Raw: raw, Path: path, PreviousLen: size}, true, nil
	}
	if index := strings.Index(raw, "|"); index >= 0 {
		left := strings.TrimSpace(raw[:index])
		right := strings.TrimSpace(raw[index+1:])
		if left == "" || right == "" || !strings.HasPrefix(right, "grep ") {
			return Command{}, true, parseErr(line, index+1, "shell pipelines are not supported")
		}
		leftFields := strings.Fields(left)
		if len(leftFields) != 2 || leftFields[0] != "cat" {
			return Command{}, true, parseErr(line, 1, "only cat may be piped to grep")
		}
		path, err := pathArg(token{value: unquoteWorkspace(leftFields[1]), column: 5}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "cat", Line: line, Raw: raw, Path: path}, true, nil
	}
	return Command{}, false, nil
}

func parseWorkspaceEcho(raw string, line int) (Command, bool, error) {
	appendMode := false
	index := strings.Index(raw, ">>")
	if index < 0 {
		index = strings.Index(raw, " > ")
		if index < 0 {
			return Command{}, false, parseErr(line, 1, "echo requires a redirection")
		}
		index += 1
	} else {
		appendMode = true
	}
	textPart := strings.TrimSpace(raw[len("echo"):index])
	pathPart := strings.TrimSpace(raw[index+2:])
	if textPart == "" || pathPart == "" {
		return Command{}, true, parseErr(line, 1, "echo requires text and a target path")
	}
	path, err := pathArg(token{value: unquoteWorkspace(pathPart), column: len(raw) - len(pathPart) + 1}, line)
	if err != nil {
		return Command{}, true, err
	}
	var parts []string
	for _, field := range strings.Fields(textPart) {
		parts = append(parts, unquoteWorkspace(field))
	}
	text := strings.Join(parts, " ")
	if strings.ContainsRune(text, 0) {
		return Command{}, true, parseErr(line, 1, "text must not contain NUL")
	}
	name := "write"
	if appendMode {
		name = "append"
	}
	return Command{Name: name, Line: line, Raw: raw, Path: path, Text: text}, true, nil
}

func workspaceTextArgs(raw string, fields []string, line int) (string, string, error) {
	marker := -1
	for i, field := range fields {
		if field == "--text" {
			marker = i
			break
		}
	}
	if marker < 1 || marker >= len(fields)-1 {
		return "", "", parseErr(line, 1, "expected --text and a path")
	}
	pathToken := fields[1]
	if marker == 1 {
		if len(fields) != 4 {
			return "", "", parseErr(line, 1, "wrong number of arguments")
		}
		pathToken = fields[3]
	} else if marker != 2 || len(fields) != 4 {
		return "", "", parseErr(line, 1, "wrong number of arguments")
	}
	path, err := pathArg(token{value: unquoteWorkspace(pathToken), column: 6}, line)
	if err != nil {
		return "", "", err
	}
	return path, unquoteWorkspace(fields[marker+1]), nil
}

func parseWorkspaceSed(raw string, fields []string, line int) (Command, bool, error) {
	if len(fields) != 4 || fields[1] != "-i" {
		return Command{}, true, parseErr(line, 1, "sed requires -i and a script")
	}
	script := unquoteWorkspace(fields[2])
	if script == "" || script[0] < '0' || script[0] > '9' {
		return Command{}, true, parseErr(line, 1, "sed requires a numbered substitution")
	}
	path, err := pathArg(token{value: unquoteWorkspace(fields[3]), column: len(raw)-len(fields[3])+1}, line)
	if err != nil {
		return Command{}, true, err
	}
	oldText, replacement, ok := splitWorkspaceSubstitution(script)
	if !ok {
		return Command{}, true, parseErr(line, 1, "sed requires a valid substitution")
	}
	return Command{Name: "write", Line: line, Raw: raw, Path: path, SourcePath: oldText, TargetPath: replacement}, true, nil
}

func splitWorkspaceSubstitution(script string) (string, string, bool) {
	index := 0
	for index < len(script) && script[index] >= '0' && script[index] <= '9' {
		index++
	}
	if index == 0 || index+2 > len(script) || script[index] != 's' || script[index+1] != '/' {
		return "", "", false
	}
	body := script[index+2:]
	if !strings.HasSuffix(body, "/") {
		return "", "", false
	}
	parts := strings.SplitN(body[:len(body)-1], "/", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func isWorkspaceInteger(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}
