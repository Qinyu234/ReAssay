package filesystem

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"regexp/syntax"
	"sort"
	"strconv"
	"strings"

	"reassay/internal/alt/kernel/access"
)

const maxPipelineBytes = 8 << 20

func (e *Engine) runPipeline(ctx context.Context, commands []Command) ([]byte, error) {
	if len(commands) == 0 {
		return nil, ErrInvalidCommand
	}
	var output []byte
	for index, command := range commands {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if index > 0 && !pipelineFilter(command.Name) {
			return nil, ErrInvalidCommand
		}
		if command.Name == "cd" || command.Name == "pwd" || command.Name == "ls" || command.Name == "find" || command.Name == "diff" || command.Name == "du" {
			if len(commands) != 1 {
				return nil, ErrInvalidCommand
			}
		}
		if index == 0 && (command.Name == "head" || command.Name == "tail" || command.Name == "wc" || command.Name == "nl" || command.Name == "read") {
			data, err := e.readPath(ctx, command.Path)
			if err != nil {
				return nil, err
			}
			output = data
		}
		var err error
		output, err = e.runReadCommand(ctx, command, output)
		if err != nil {
			return nil, err
		}
		if len(output) > maxPipelineBytes {
			return nil, ErrTooLarge
		}
	}
	return output, nil
}

func pipelineFilter(name string) bool {
	switch name {
	case "grep", "head", "tail", "wc", "nl", "read", "tee":
		return true
	default:
		return false
	}
}

func (e *Engine) runReadCommand(ctx context.Context, command Command, input []byte) ([]byte, error) {
	if command.Name == "tee" {
		return append([]byte(nil), input...), nil
	}
	if len(input) > 0 || command.Name == "grep" || command.Name == "head" || command.Name == "tail" || command.Name == "wc" || command.Name == "nl" || command.Name == "read" {
		if command.Name != "grep" && command.Name != "head" && command.Name != "tail" && command.Name != "wc" && command.Name != "nl" && command.Name != "read" {
			return nil, ErrInvalidCommand
		}
	}
	switch command.Name {
	case "pwd":
		return []byte("/" + strings.TrimPrefix(e.cwd, ".") + "\n"), nil
	case "cd":
		target, err := e.resolvePath(command.Path, true)
		if err != nil {
			return nil, err
		}
		state, err := e.State(target)
		if err != nil {
			return nil, err
		}
		if !state.Exists || state.Kind != "directory" {
			return nil, ErrNotFound
		}
		e.cwd = target
		return nil, nil
	case "echo":
		return []byte(command.Text), nil
	case "stat":
		state, err := e.State(command.Path)
		if err != nil {
			return nil, err
		}
		e.recordState(state.Path)
		if !state.Exists {
			return nil, ErrNotFound
		}
		return []byte(fmt.Sprintf("%s %s %d %d %s\n", state.Path, state.Kind, state.Size, state.Mode, state.SHA256)), nil
	case "cat":
		if len(input) > 0 {
			return append([]byte(nil), input...), nil
		}
		var output bytes.Buffer
		for _, target := range command.PathList {
			data, err := e.readPath(ctx, target)
			if err != nil {
				return nil, err
			}
			output.Write(data)
			if output.Len() > maxPipelineBytes {
				return nil, ErrTooLarge
			}
		}
		return output.Bytes(), nil
	case "head", "tail":
		return filterLines(command, input)
	case "wc":
		return countWords(command, input)
	case "nl", "read":
		return numberLines(command, input)
	case "grep":
		return e.grepCommand(ctx, command, input)
	case "ls":
		return e.listDirectory(command)
	case "find":
		return e.findCommand(command)
	case "diff":
		return e.diffCommand(ctx, command)
	case "du":
		return e.duCommand(ctx, command)
	default:
		return nil, ErrInvalidCommand
	}
}

func (e *Engine) readPath(ctx context.Context, value string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	target, err := e.resolvePath(value, false)
	if err != nil {
		return nil, err
	}
	state, err := e.State(target)
	if err != nil {
		return nil, err
	}
	e.recordState(target)
	if !state.Exists {
		return nil, ErrNotFound
	}
	if state.Kind != "file" {
		return nil, ErrPathUnsafe
	}
	data, err := e.root.ReadFile(target)
	if err != nil {
		return nil, err
	}
	if len(data) > 8<<20 {
		return nil, ErrTooLarge
	}
	return data, nil
}

func filterLines(command Command, input []byte) ([]byte, error) {
	text := string(input)
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	count, _ := strconv.Atoi(command.Flags["count"])
	if count > len(lines) {
		count = len(lines)
	}
	if command.Name == "head" {
		lines = lines[:count]
	} else if len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	output := strings.Join(lines, "\n")
	if len(lines) > 0 {
		output += "\n"
	}
	return []byte(output), nil
}

func countWords(command Command, input []byte) ([]byte, error) {
	var count int
	switch command.Flags["mode"] {
	case "bytes":
		count = len(input)
	case "words":
		count = len(strings.Fields(string(input)))
	default:
		count = bytes.Count(input, []byte{'\n'})
		if len(input) > 0 && input[len(input)-1] != '\n' {
			count++
		}
	}
	return []byte(strconv.Itoa(count) + "\n"), nil
}

func numberLines(command Command, input []byte) ([]byte, error) {
	lines := strings.Split(string(input), "\n")
	start, _ := strconv.Atoi(command.Flags["start"])
	end, _ := strconv.Atoi(command.Flags["end"])
	if start < 1 {
		start = 1
	}
	if start > len(lines) {
		return nil, nil
	}
	last := len(lines)
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		last--
	}
	if end > 0 && end < last {
		last = end
	}
	var output strings.Builder
	for index := start; index <= last; index++ {
		line := fmt.Sprintf("%6d\t%s\n", index, lines[index-1])
		if output.Len()+len(line) > 4096 {
			if output.Len() == 0 && len(line) > 4096 {
				output.WriteString(line[:4096])
			}
			break
		}
		output.WriteString(line)
	}
	return []byte(output.String()), nil
}

func CompilePattern(pattern string, fixed, ignoreCase bool) (*regexp.Regexp, error) {
	if len(pattern) == 0 || len(pattern) > 256 {
		return nil, ErrInvalidCommand
	}
	if fixed {
		pattern = regexp.QuoteMeta(pattern)
	}
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	parsed, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil || countRegexNodes(parsed) > 2048 {
		return nil, ErrInvalidCommand
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, ErrInvalidCommand
	}
	return compiled, nil
}

func countRegexNodes(expression *syntax.Regexp) int {
	if expression == nil {
		return 0
	}
	count := 1
	for _, child := range expression.Sub {
		count += countRegexNodes(child)
	}
	return count
}

func compileRE2(pattern string, ignoreCase bool) (*regexp.Regexp, error) {
	return CompilePattern(pattern, false, ignoreCase)
}

func (e *Engine) grepCommand(ctx context.Context, command Command, input []byte) ([]byte, error) {
	pattern := command.Flags["pattern"]
	fixed := command.Flags["fixed"] == "true"
	ignoreCase := command.Flags["ignore_case"] == "true"
	numbered := command.Flags["number"] == "true"
	var matcher *regexp.Regexp
	if !fixed {
		var err error
		matcher, err = CompilePattern(pattern, false, ignoreCase)
		if err != nil {
			return nil, err
		}
	}
	if len(input) > 0 {
		return []byte(strings.Join(grepText(input, pattern, fixed, ignoreCase, numbered, matcher, ""), "")), nil
	}
	paths := command.PathList
	if len(paths) == 0 {
		paths = []string{"."}
	}
	matches := make([]string, 0)
	matchedBytes := 0
	for _, target := range paths {
		resolved, err := e.resolvePath(target, true)
		if err != nil {
			return nil, err
		}
		state, err := e.State(resolved)
		if err != nil {
			return nil, err
		}
		e.recordState(resolved)
		if state.Exists && state.Kind == "file" {
			data, err := e.root.ReadFile(resolved)
			if err != nil {
				return nil, err
			}
			found := grepText(data, pattern, fixed, ignoreCase, numbered, matcher, resolved)
			for _, match := range found {
				matchedBytes += len(match)
			}
			if matchedBytes > 1<<20 {
				return nil, ErrTooLarge
			}
			matches = append(matches, found...)
			continue
		}
		if !state.Exists || state.Kind != "directory" {
			return nil, ErrPathUnsafe
		}
		err = fs.WalkDir(e.root.FS(), resolved, func(filePath string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.Type()&os.ModeSymlink != 0 || !entry.Type().IsRegular() {
				return nil
			}
			if _, err := ValidatePath(filePath, false); err != nil {
				return nil
			}
			data, err := e.root.ReadFile(filePath)
			if err != nil {
				return err
			}
			found := grepText(data, pattern, fixed, ignoreCase, numbered, matcher, filePath)
			for _, match := range found {
				matchedBytes += len(match)
			}
			if matchedBytes > 1<<20 {
				return ErrTooLarge
			}
			matches = append(matches, found...)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return []byte(strings.Join(matches, "")), nil
}

func grepText(data []byte, pattern string, fixed, ignoreCase, numbered bool, matcher *regexp.Regexp, source string) []string {
	lines := strings.Split(string(data), "\n")
	matches := make([]string, 0)
	for index, line := range lines {
		matched := false
		if fixed {
			if ignoreCase {
				matched = strings.Contains(strings.ToLower(line), strings.ToLower(pattern))
			} else {
				matched = strings.Contains(line, pattern)
			}
		} else {
			matched = matcher.MatchString(line)
		}
		if !matched {
			continue
		}
		prefix := ""
		if source != "" {
			prefix = source + ":"
		}
		if numbered {
			prefix += strconv.Itoa(index+1) + ":"
		}
		matches = append(matches, prefix+line+"\n")
	}
	return matches
}

func (e *Engine) listDirectory(command Command) ([]byte, error) {
	target := command.Path
	if target == "" {
		target = "."
	}
	resolved, err := e.resolvePath(target, true)
	if err != nil {
		return nil, err
	}
	state, err := e.State(resolved)
	if err != nil {
		return nil, err
	}
	e.recordState(resolved)
	if !state.Exists || state.Kind != "directory" {
		return nil, ErrPathUnsafe
	}
	entries, err := e.root.Open(resolved)
	if err != nil {
		return nil, err
	}
	infos, err := entries.Readdir(-1)
	_ = entries.Close()
	if err != nil {
		return nil, err
	}
	sort.Slice(infos, func(left, right int) bool { return infos[left].Name() < infos[right].Name() })
	var output strings.Builder
	for _, info := range infos {
		if command.Flags["all"] != "true" && strings.HasPrefix(info.Name(), ".") {
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, ErrPathUnsafe
		}
		if command.Long {
			fmt.Fprintf(&output, "%s %8d %s\n", info.Mode().String(), info.Size(), info.Name())
		} else {
			output.WriteString(info.Name() + "\n")
		}
	}
	return []byte(output.String()), nil
}

func (e *Engine) findCommand(command Command) ([]byte, error) {
	resolved, err := e.resolvePath(command.Path, true)
	if err != nil {
		return nil, err
	}
	matches := make([]string, 0)
	err = fs.WalkDir(e.root.FS(), resolved, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return ErrPathUnsafe
		}
		name := strings.TrimPrefix(filePath, resolved)
		name = strings.TrimPrefix(name, "/")
		if name == "" {
			name = path.Base(filePath)
		}
		if access.MatchPathGlobLinear(command.Flags["glob"], name) {
			matches = append(matches, filePath+"\n")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return []byte(strings.Join(matches, "")), nil
}

func (e *Engine) diffCommand(ctx context.Context, command Command) ([]byte, error) {
	left, err := e.readPath(ctx, command.SourcePath)
	if err != nil {
		return nil, err
	}
	right, err := e.readPath(ctx, command.TargetPath)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(left, right) {
		return nil, nil
	}
	return []byte(fmt.Sprintf("--- %s\n+++ %s\nfiles differ\n", command.SourcePath, command.TargetPath)), nil
}

func (e *Engine) duCommand(ctx context.Context, command Command) ([]byte, error) {
	target := command.Path
	if target == "" {
		target = "."
	}
	resolved, err := e.resolvePath(target, true)
	if err != nil {
		return nil, err
	}
	state, err := e.State(resolved)
	if err != nil {
		return nil, err
	}
	if state.Kind == "file" {
		return []byte(fmt.Sprintf("%d\t%s\n", state.Size, resolved)), nil
	}
	var total int64
	err = fs.WalkDir(e.root.FS(), resolved, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return ErrPathUnsafe
		}
		if entry.Type().IsRegular() {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			total += info.Size()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("%d\t%s\n", total, resolved)), nil
}

func (e *Engine) ReadFile(relative string) ([]byte, PathState, error) {
	data, err := e.readPath(context.Background(), relative)
	state, stateErr := e.State(relative)
	if stateErr != nil {
		return nil, PathState{}, stateErr
	}
	return data, state, err
}
