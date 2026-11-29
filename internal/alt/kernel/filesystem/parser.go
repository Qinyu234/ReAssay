package filesystem

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/id"
)

const maxSourceBytes = 1 << 20

type Command struct {
	Name       string
	Line       int
	Raw        string
	Path       string
	PathList   []string
	SourcePath string
	TargetPath string
	Text       string
	Long       bool
	Args       []string
	Flags      map[string]string
	Redirect   string
	Append     bool
	Stages     []Command
	Sed        *SedInstruction
}

type ParseError struct {
	Line    int
	Column  int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("filesystem: line %d, column %d: %s", e.Line, e.Column, e.Message)
}

type lexToken struct {
	Value    string
	Operator string
	Column   int
}

type SedInstruction struct {
	Action      string
	Addressed   bool
	Start       int
	End         int
	Pattern     string
	Replacement string
	Global      bool
	Text        string
}

func Parse(source string) ([]Command, error) {
	if len(source) > maxSourceBytes || !utf8.ValidString(source) {
		return nil, &ParseError{Line: 1, Column: 1, Message: "source must be valid UTF-8 within 1 MiB"}
	}
	lines := strings.Split(source, "\n")
	commands := make([]Command, 0, len(lines))
	for lineIndex, rawLine := range lines {
		raw := strings.TrimSpace(rawLine)
		if raw == "" {
			continue
		}
		tokens, err := lexLine(raw, lineIndex+1)
		if err != nil {
			return nil, err
		}
		stages, err := parsePipeline(tokens, lineIndex+1, raw)
		if err != nil {
			return nil, err
		}
		for index := range stages {
			if stages[index].Name == "tee" && index != len(stages)-1 {
				return nil, parseError(lineIndex+1, 1, "tee must terminate the pipeline")
			}
			if err := validateCommand(stages[index], index == len(stages)-1); err != nil {
				return nil, err
			}
		}
		command := stages[0]
		command.Raw = raw
		command.Stages = stages
		commands = append(commands, command)
	}
	if len(commands) == 0 {
		return nil, &ParseError{Line: 1, Column: 1, Message: "source contains no commands"}
	}
	return commands, nil
}

func Compile(registry *ToolRegistry, source string) (Plan, access.Decision, error) {
	commands, err := Parse(source)
	if err != nil {
		return Plan{}, access.Decision{Outcome: access.OutcomeDenied, ReasonCode: "invalid_command"}, err
	}
	plan := Plan{Source: source, VerifyAfter: true, Stages: make([]StagePlan, 0, len(commands))}
	operationID, err := id.New("op")
	if err != nil {
		return Plan{}, access.Decision{Outcome: access.OutcomeDenied, ReasonCode: "internal"}, err
	}
	plan.ID = operationID
	for stageIndex, command := range commands {
		stage := StagePlan{Index: stageIndex, Raw: command.Raw, Commands: command.Stages}
		atoms, err := compileStage(stageIndex, command)
		if err != nil {
			return Plan{}, access.Decision{Outcome: access.OutcomeDenied, ReasonCode: errorCode(err)}, err
		}
		stage.Atoms = atoms
		plan.Stages = append(plan.Stages, stage)
	}
	return plan, access.Decision{Outcome: access.OutcomeApplied}, nil
}

func compileStage(stageIndex int, command Command) ([]AtomPlan, error) {
	pipeline := command.Stages
	if len(pipeline) == 0 {
		pipeline = []Command{command}
	}
	last := pipeline[len(pipeline)-1]
	if last.Name == "tee" && last.Flags["write_text"] == "true" {
		atom, err := newAtomPlan(stageIndex, AtomKindSplice, []string{last.TargetPath})
		if err != nil {
			return nil, err
		}
		atom.TargetPath = last.TargetPath
		atom.Text = last.Text
		atom.Append = last.Flags["append"] == "true"
		return []AtomPlan{atom}, nil
	}
	if last.Name == "tee" {
		paths := append([]string(nil), last.Args...)
		atoms := make([]AtomPlan, 0, len(paths))
		for _, path := range paths {
			atom, err := newAtomPlan(stageIndex, AtomKindSplice, []string{path})
			if err != nil {
				return nil, err
			}
			atom.TargetPath = path
			atom.Dynamic = true
			atom.Append = last.Flags["append"] == "true"
			atoms = append(atoms, atom)
		}
		return atoms, nil
	}
	if last.Redirect != "" {
		if !pipelineSource(pipeline) {
			return nil, ErrInvalidCommand
		}
		atom, err := newAtomPlan(stageIndex, AtomKindSplice, []string{last.Redirect})
		if err != nil {
			return nil, err
		}
		atom.TargetPath = last.Redirect
		atom.Append = last.Append
		atom.Dynamic = last.Name != "echo"
		atom.Text = last.Text
		return []AtomPlan{atom}, nil
	}
	for _, stage := range pipeline {
		switch stage.Name {
		case "touch", "write", "append", "mkdir", "rmdir", "rm", "mv", "cp", "truncate", "sed":
			if len(pipeline) != 1 {
				return nil, ErrInvalidCommand
			}
			if stage.TargetPath == "" {
				stage.TargetPath = stage.Path
			}
			kind, paths := mutationKind(stage)
			atom, err := newAtomPlan(stageIndex, kind, paths)
			if err != nil {
				return nil, err
			}
			atom.SourcePath = stage.SourcePath
			atom.TargetPath = stage.TargetPath
			atom.Text = stage.Text
			atom.Append = stage.Name == "append"
			atom.CreateOnly = stage.Name == "cp" || stage.Name == "touch"
			atom.RemoveDirectory = stage.Name == "rmdir"
			atom.Sed = stage.Sed
			if stage.Name == "truncate" {
				size, _ := strconv.ParseInt(stage.Flags["size"], 10, 64)
				atom.Size = size
				atom.Truncate = true
			}
			if stage.Name == "mkdir" {
				atom.Mode = 0o755
			}
			return []AtomPlan{atom}, nil
		}
	}
	paths := make([]string, 0)
	for _, stage := range pipeline {
		paths = append(paths, stage.Path, stage.SourcePath, stage.TargetPath)
	}
	paths = compactPaths(paths)
	atom, err := newAtomPlan(stageIndex, AtomKindReadFile, paths)
	if err != nil {
		return nil, err
	}
	return []AtomPlan{atom}, nil
}

func mutationKind(command Command) (string, []string) {
	switch command.Name {
	case "mkdir", "rmdir":
		return AtomKindMkdir, []string{command.Path}
	case "rm":
		return AtomKindUnlinkQuarantine, []string{command.Path}
	case "mv":
		return AtomKindRename, []string{command.SourcePath, command.TargetPath}
	case "cp":
		return AtomKindSplice, []string{command.SourcePath, command.TargetPath}
	case "truncate", "sed":
		return AtomKindSplice, []string{command.Path}
	default:
		return AtomKindSplice, []string{command.TargetPath}
	}
}

func newAtomPlan(stageIndex int, kind string, paths []string) (AtomPlan, error) {
	atomID, err := id.New("atm")
	if err != nil {
		return AtomPlan{}, err
	}
	return AtomPlan{ID: atomID, Kind: kind, StageIndex: stageIndex, Paths: compactPaths(paths)}, nil
}

func parsePipeline(tokens []lexToken, line int, raw string) ([]Command, error) {
	segments := make([][]lexToken, 0)
	current := make([]lexToken, 0)
	for _, token := range tokens {
		if token.Operator == "|" {
			if len(current) == 0 {
				return nil, parseError(line, token.Column, "empty pipeline stage")
			}
			segments = append(segments, current)
			current = nil
			continue
		}
		current = append(current, token)
	}
	if len(current) == 0 {
		return nil, parseError(line, len(raw)+1, "empty pipeline stage")
	}
	segments = append(segments, current)
	commands := make([]Command, 0, len(segments))
	for index, segment := range segments {
		command, err := parseCommand(segment, line, raw)
		if err != nil {
			return nil, err
		}
		if index < len(segments)-1 && command.Redirect != "" {
			return nil, parseError(line, 1, "redirect must terminate the pipeline")
		}
		commands = append(commands, command)
	}
	return commands, nil
}

func parseCommand(tokens []lexToken, line int, raw string) (Command, error) {
	values := make([]string, 0, len(tokens))
	for _, token := range tokens {
		if token.Operator != "" {
			values = append(values, token.Operator)
		} else {
			values = append(values, token.Value)
		}
	}
	command := Command{Line: line, Raw: raw, Flags: make(map[string]string)}
	arguments := values
	if len(values) >= 4 && values[0] == "echo" && values[1] == ">>" {
		command.Redirect = values[2]
		command.Append = true
		arguments = append([]string{"echo"}, values[3:]...)
	} else {
		redirectIndex := -1
		for index, value := range values {
			if value == ">" || value == ">>" {
				if redirectIndex >= 0 || index+2 != len(values) {
					return Command{}, parseError(line, 1, "redirect requires one final target")
				}
				redirectIndex = index
			}
		}
		if redirectIndex >= 0 {
			command.Redirect = values[redirectIndex+1]
			command.Append = values[redirectIndex] == ">>"
			arguments = values[:redirectIndex]
		}
	}
	if len(arguments) == 0 {
		return Command{}, parseError(line, 1, "command is required")
	}
	command.Name = arguments[0]
	command.Args = arguments[1:]
	if err := populateCommand(&command); err != nil {
		if errors.Is(err, ErrInvalidCommand) {
			return Command{}, parseError(line, 1, err.Error())
		}
		return Command{}, err
	}
	return command, nil
}

func populateCommand(command *Command) error {
	arguments := command.Args
	switch command.Name {
	case "pwd":
		return requireCount(command, 0, 0)
	case "cd":
		return requireCount(command, 1, 1)
	case "ls":
		return parseLs(command)
	case "stat":
		return requireCount(command, 1, 1)
	case "cat":
		if len(arguments) == 0 {
			return ErrInvalidCommand
		}
		command.Paths(arguments)
	case "head", "tail":
		return parseHeadTail(command)
	case "wc":
		return parseWc(command)
	case "nl", "read":
		return parseRead(command)
	case "grep":
		if err := parseGrep(command); err != nil {
			return err
		}
		_, err := CompilePattern(command.Flags["pattern"], command.Flags["fixed"] == "true", command.Flags["ignore_case"] == "true")
		return err
	case "find":
		return parseFind(command)
	case "diff":
		return requireCount(command, 2, 2)
	case "du":
		return parseDu(command)
	case "touch", "mkdir", "rmdir", "rm":
		if err := requireCount(command, 1, 1); err != nil {
			return err
		}
		command.Path = arguments[0]
	case "write", "append":
		if len(arguments) < 3 || arguments[1] != "--text" {
			return ErrInvalidCommand
		}
		command.Path = arguments[0]
		command.Text = strings.Join(arguments[2:], " ")
	case "echo":
		if len(arguments) > 0 && arguments[0] == "-n" {
			command.Flags["newline"] = "false"
			arguments = arguments[1:]
		}
		command.Text = strings.Join(arguments, " ")
		if command.Redirect == "" && command.Flags["newline"] != "false" {
			command.Text += "\n"
		} else if command.Redirect != "" && command.Flags["newline"] != "false" {
			command.Text += "\n"
		}
	case "tee":
		appendMode := false
		if len(arguments) > 0 && arguments[0] == "-a" {
			appendMode = true
			arguments = arguments[1:]
		}
		if len(arguments) >= 3 && arguments[1] == "--text" {
			command.Path = arguments[0]
			command.TargetPath = arguments[0]
			command.Text = strings.Join(arguments[2:], " ")
			command.Args = []string{arguments[0]}
			command.Flags["append"] = strconv.FormatBool(appendMode)
			command.Flags["write_text"] = "true"
			return nil
		}
		if len(arguments) == 0 {
			return ErrInvalidCommand
		}
		command.Args = arguments
		command.Flags["append"] = strconv.FormatBool(appendMode)
	case "truncate":
		if len(arguments) != 3 || arguments[0] != "-s" {
			return ErrInvalidCommand
		}
		pathValue := arguments[2]
		sizeValue := arguments[1]
		size, err := strconv.ParseInt(sizeValue, 10, 64)
		if err != nil || size < 0 || size > 8<<20 {
			return ErrInvalidCommand
		}
		command.Path = pathValue
		command.Flags["size"] = strconv.FormatInt(size, 10)
	case "cp", "mv":
		return requireCount(command, 2, 2)
	case "sed":
		if len(arguments) != 3 || arguments[0] != "-i" {
			return ErrInvalidCommand
		}
		instruction, err := parseSed(arguments[1])
		if err != nil {
			return err
		}
		command.Path = arguments[2]
		command.Sed = instruction
		if instruction.Action == "s" {
			if _, err := compileRE2(instruction.Pattern, false); err != nil {
				return err
			}
		}
	default:
		return ErrInvalidCommand
	}
	if command.Redirect != "" && command.Name != "echo" && len(command.Stages) == 0 {
	}
	return nil
}

func (c *Command) Paths(values []string) {
	c.Args = values
	c.PathList = append([]string(nil), values...)
	if len(values) > 0 {
		c.Path = values[0]
	}
	if len(values) > 1 {
		c.SourcePath = values[0]
		c.TargetPath = values[1]
	}
}

func parseLs(command *Command) error {
	long := false
	all := false
	paths := make([]string, 0)
	for _, argument := range command.Args {
		switch argument {
		case "-a":
			all = true
		case "-l", "--long":
			long = true
		default:
			if strings.HasPrefix(argument, "-") {
				return ErrInvalidCommand
			}
			paths = append(paths, argument)
		}
	}
	if len(paths) > 1 {
		return ErrInvalidCommand
	}
	command.Flags["all"] = strconv.FormatBool(all)
	command.Flags["long"] = strconv.FormatBool(long)
	command.Long = long
	if len(paths) == 1 {
		command.Path = paths[0]
	}
	return nil
}

func parseHeadTail(command *Command) error {
	count := 10
	index := 0
	if index < len(command.Args) && command.Args[index] == "-n" {
		if index+1 >= len(command.Args) {
			return ErrInvalidCommand
		}
		value, err := strconv.Atoi(command.Args[index+1])
		if err != nil || value < 0 || value > 100000 {
			return ErrInvalidCommand
		}
		count = value
		index += 2
	}
	if len(command.Args)-index != 1 {
		return ErrInvalidCommand
	}
	command.Path = command.Args[index]
	command.Flags["count"] = strconv.Itoa(count)
	return nil
}

func parseWc(command *Command) error {
	mode := "lines"
	index := 0
	if index < len(command.Args) && strings.HasPrefix(command.Args[index], "-") {
		switch command.Args[index] {
		case "-l", "-c", "-w":
			mode = command.Args[index][1:]
		default:
			return ErrInvalidCommand
		}
		index++
	}
	if len(command.Args)-index == 0 {
		return ErrInvalidCommand
	}
	command.Paths(command.Args[index:])
	command.Flags["mode"] = mode
	return nil
}

func parseRead(command *Command) error {
	if len(command.Args) < 1 || len(command.Args) > 3 {
		return ErrInvalidCommand
	}
	command.Path = command.Args[0]
	start, end := 1, 0
	var err error
	if len(command.Args) >= 2 {
		start, err = strconv.Atoi(command.Args[1])
		if err != nil || start < 1 {
			return ErrInvalidCommand
		}
	}
	if len(command.Args) == 3 {
		end, err = strconv.Atoi(command.Args[2])
		if err != nil || end < start {
			return ErrInvalidCommand
		}
	}
	command.Flags["start"] = strconv.Itoa(start)
	command.Flags["end"] = strconv.Itoa(end)
	return nil
}

func parseGrep(command *Command) error {
	index := 0
	flags := command.Flags
	for index < len(command.Args) && strings.HasPrefix(command.Args[index], "-") {
		switch command.Args[index] {
		case "-n":
			flags["number"] = "true"
		case "-i":
			flags["ignore_case"] = "true"
		case "-F":
			flags["fixed"] = "true"
		default:
			return ErrInvalidCommand
		}
		index++
	}
	if len(command.Args)-index < 1 {
		return ErrInvalidCommand
	}
	flags["pattern"] = command.Args[index]
	if len(command.Args)-index > 1 {
		command.PathList = append([]string(nil), command.Args[index+1:]...)
		command.Path = command.PathList[0]
	}
	return nil
}

func parseFind(command *Command) error {
	if len(command.Args) != 3 || command.Args[1] != "-name" {
		return ErrInvalidCommand
	}
	command.Path = command.Args[0]
	command.Flags["glob"] = command.Args[2]
	return nil
}

func parseDu(command *Command) error {
	index := 0
	if index < len(command.Args) && command.Args[index] == "-s" {
		command.Flags["summary"] = "true"
		index++
	}
	if len(command.Args)-index > 1 {
		return ErrInvalidCommand
	}
	if len(command.Args)-index == 1 {
		command.Path = command.Args[index]
	}
	return nil
}

func parseSed(script string) (*SedInstruction, error) {
	instruction := &SedInstruction{Start: 1}
	index := 0
	for index < len(script) && script[index] >= '0' && script[index] <= '9' {
		index++
	}
	if index > 0 {
		start, err := strconv.Atoi(script[:index])
		if err != nil || start < 1 {
			return nil, ErrInvalidCommand
		}
		instruction.Start = start
		instruction.Addressed = true
	}
	if index < len(script) && script[index] == ',' {
		if !instruction.Addressed {
			return nil, ErrInvalidCommand
		}
		index++
		endText := script[index:]
		end := 0
		for end < len(endText) && endText[end] >= '0' && endText[end] <= '9' {
			end++
		}
		if end == 0 {
			return nil, ErrInvalidCommand
		}
		endValue, err := strconv.Atoi(endText[:end])
		if err != nil || endValue < instruction.Start {
			return nil, ErrInvalidCommand
		}
		instruction.End = endValue
		index += end
	}
	if index >= len(script) {
		return nil, ErrInvalidCommand
	}
	instruction.Action = script[index : index+1]
	index++
	switch instruction.Action {
	case "d":
		if !instruction.Addressed || index != len(script) || instruction.End == 0 {
			return nil, ErrInvalidCommand
		}
	case "a", "i":
		if !instruction.Addressed || index >= len(script) || instruction.End != 0 {
			return nil, ErrInvalidCommand
		}
		instruction.Text = script[index:]
	case "s":
		if !instruction.Addressed || index >= len(script) {
			return nil, ErrInvalidCommand
		}
		delimiter := script[index]
		index++
		pattern, next, err := readDelimited(script, index, delimiter)
		if err != nil || next >= len(script) {
			return nil, ErrInvalidCommand
		}
		replacement, next, err := readDelimited(script, next, delimiter)
		if err != nil {
			return nil, ErrInvalidCommand
		}
		if next < len(script) && script[next] == 'g' {
			instruction.Global = true
			next++
		}
		if next != len(script) {
			return nil, ErrInvalidCommand
		}
		instruction.Pattern = pattern
		instruction.Replacement = replacement
	default:
		return nil, ErrInvalidCommand
	}
	return instruction, nil
}

func readDelimited(value string, start int, delimiter byte) (string, int, error) {
	var output strings.Builder
	escaped := false
	for index := start; index < len(value); index++ {
		character := value[index]
		if escaped {
			output.WriteByte(character)
			escaped = false
			continue
		}
		if character == '\\' {
			escaped = true
			continue
		}
		if character == delimiter {
			return output.String(), index + 1, nil
		}
		output.WriteByte(character)
	}
	return "", 0, ErrInvalidCommand
}

func validateCommand(command Command, last bool) error {
	if command.Redirect != "" {
		if !last || command.Name == "tee" {
			return ErrInvalidCommand
		}
		if _, err := ValidatePath(command.Redirect, false); err != nil {
			return err
		}
	}
	for _, path := range commandPaths(command) {
		if _, err := ValidatePath(path, command.Name == "cd" || command.Name == "ls" || command.Name == "find" || command.Name == "du" || command.Name == "grep" && len(command.Args) == 0); err != nil {
			return err
		}
	}
	return nil
}

func commandPaths(command Command) []string {
	paths := make([]string, 0)
	add := func(path string) {
		if path != "" {
			paths = append(paths, path)
		}
	}
	add(command.Path)
	add(command.SourcePath)
	add(command.TargetPath)
	for _, path := range command.PathList {
		add(path)
	}
	for _, argument := range command.Args {
		if command.Name == "tee" {
			add(argument)
		}
	}
	return paths
}

func pipelineSource(commands []Command) bool {
	if len(commands) == 0 {
		return false
	}
	for _, command := range commands {
		switch command.Name {
		case "echo", "cat", "head", "tail", "grep", "find", "diff", "nl", "read", "wc":
		default:
			return false
		}
	}
	return true
}

func lexLine(line string, lineNumber int) ([]lexToken, error) {
	if strings.IndexByte(line, 0) >= 0 {
		return nil, parseError(lineNumber, 1, "NUL is not allowed in command source")
	}
	tokens := make([]lexToken, 0)
	for index := 0; index < len(line); {
		if unicode.IsSpace(rune(line[index])) {
			index++
			continue
		}
		start := index
		if line[index] == '|' {
			tokens = append(tokens, lexToken{Operator: "|", Column: index + 1})
			index++
			continue
		}
		if line[index] == '>' {
			operator := ">"
			if index+1 < len(line) && line[index+1] == '>' {
				operator = ">>"
				index++
			}
			tokens = append(tokens, lexToken{Operator: operator, Column: start + 1})
			index++
			continue
		}
		var output strings.Builder
		quote := byte(0)
		for index < len(line) {
			character := line[index]
			if quote == 0 && unicode.IsSpace(rune(character)) {
				break
			}
			if quote == 0 && (character == '|' || character == '>') {
				break
			}
			if quote == 0 && strings.ContainsRune(";&<`$#", rune(character)) {
				return nil, parseError(lineNumber, index+1, "shell syntax is not registered")
			}
			if character == '\'' || character == '"' {
				if quote == 0 {
					quote = character
					index++
					continue
				}
				if quote == character {
					quote = 0
					index++
					continue
				}
			}
			if character == '\\' {
				index++
				if index >= len(line) {
					return nil, parseError(lineNumber, index+1, "unfinished escape")
				}
				output.WriteByte(line[index])
				index++
				continue
			}
			output.WriteByte(character)
			index++
		}
		if quote != 0 {
			return nil, parseError(lineNumber, start+1, "unterminated quote")
		}
		if output.Len() == 0 && start == index {
			return nil, parseError(lineNumber, start+1, "empty token")
		}
		tokens = append(tokens, lexToken{Value: output.String(), Column: start + 1})
	}
	return tokens, nil
}

func requireCount(command *Command, minimum, maximum int) error {
	if len(command.Args) < minimum || len(command.Args) > maximum {
		return ErrInvalidCommand
	}
	command.SourcePath = ""
	command.TargetPath = ""
	if minimum >= 1 && len(command.Args) > 0 {
		command.Path = command.Args[0]
	}
	if len(command.Args) > 1 {
		command.SourcePath = command.Args[0]
		command.TargetPath = command.Args[1]
	}
	return nil
}

func compactPaths(paths []string) []string {
	output := make([]string, 0, len(paths))
	seen := make(map[string]struct{})
	for _, path := range paths {
		if path == "" {
			continue
		}
		if _, exists := seen[path]; exists {
			continue
		}
		seen[path] = struct{}{}
		output = append(output, path)
	}
	return output
}

func parseError(line, column int, message string) *ParseError {
	return &ParseError{Line: line, Column: column, Message: message}
}

func errorCode(err error) string {
	if errors.Is(err, ErrPathUnsafe) {
		return "path_unsafe"
	}
	if errors.Is(err, ErrTooLarge) {
		return "too_large"
	}
	return "invalid_command"
}
