package filesystem

import "strings"

func parseAliasLine(raw string, line int) (Command, bool, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return Command{}, false, nil
	}
	switch fields[0] {
	case "pwd":
		if len(fields) != 1 {
			return Command{}, false, nil
		}
		return Command{Name: "ls", Line: line, Raw: raw}, true, nil
	case "cd":
		if len(fields) != 2 {
			return Command{}, false, parseErr(line, 1, "cd requires one path")
		}
		path, err := pathArg(token{value: fields[1], column: 4}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "ls", Line: line, Raw: raw, Path: path}, true, nil
	case "touch":
		if len(fields) != 2 {
			return Command{}, false, parseErr(line, 1, "touch requires one path")
		}
		path, err := pathArg(token{value: fields[1], column: 7}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "write", Line: line, Raw: raw, Path: path}, true, nil
	case "head":
		if len(fields) != 4 || fields[1] != "-n" || !isInteger(fields[2]) {
			return Command{}, false, parseErr(line, 1, "head requires -n N and a path")
		}
		path, err := pathArg(token{value: fields[3], column: 11}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "cat", Line: line, Raw: raw, Path: path}, true, nil
	case "truncate":
		return Command{}, true, parseErr(line, 1, "truncate is not supported by this parser")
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
		path, err := pathArg(token{value: leftFields[1], column: 5}, line)
		if err != nil {
			return Command{}, true, err
		}
		return Command{Name: "cat", Line: line, Raw: raw, Path: path}, true, nil
	}
	return Command{}, false, nil
}

func isInteger(value string) bool {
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
