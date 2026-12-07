package preset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/reassay/reassay/internal/provider"
)

const (
	ToolRead           = "Read"
	ToolEdit           = "Edit"
	ToolWrite          = "Write"
	ToolGrep           = "Grep"
	ToolGlob           = "Glob"
	ToolCommand        = "Command"
	AliasStringReplace = "StringReplace"
	AliasLs            = "Ls"
)

var ErrInvalidCall = errors.New("preset: invalid tool call")

const (
	maxLineNumber           = 1_000_000_000
	readWindowSpan          = 499
	maxExpectedReplacements = 1_000_000
	maxDepthUnbounded       = 1_000_000
)

type ToolDef = provider.Tool

func ToolDefs() []ToolDef {
	schema := func(raw string) json.RawMessage { return json.RawMessage(raw) }
	return []ToolDef{
		{Type: "function", Function: provider.ToolFunction{Name: ToolRead, Description: "Read a line window.", Parameters: schema(`{"type":"object","properties":{"path":{"type":"string"},"start_line":{"type":"integer","minimum":1},"end_line":{"type":"integer","minimum":1}},"required":["path"],"additionalProperties":false}`)}},
		{Type: "function", Function: provider.ToolFunction{Name: ToolEdit, Description: "Exact unique replacement; no fuzzy matching.", Parameters: schema(`{"type":"object","properties":{"path":{"type":"string"},"old_string":{"type":"string","minLength":1},"new_string":{"type":"string"},"expected_replacements":{"type":"integer","minimum":1}},"required":["path","old_string","new_string"],"additionalProperties":false}`)}},
		{Type: "function", Function: provider.ToolFunction{Name: ToolWrite, Description: "Create or overwrite a file.", Parameters: schema(`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}`)}},
		{Type: "function", Function: provider.ToolFunction{Name: ToolGrep, Description: "Search file contents.", Parameters: schema(`{"type":"object","properties":{"pattern":{"type":"string","minLength":1},"path_prefix":{"type":"string"},"literal":{"type":"boolean"}},"required":["pattern"],"additionalProperties":false}`)}},
		{Type: "function", Function: provider.ToolFunction{Name: ToolGlob, Description: "List or glob workspace paths.", Parameters: schema(`{"type":"object","properties":{"dir_path":{"type":"string"},"pattern":{"type":"string"},"max_depth":{"type":"integer","minimum":0}},"required":["dir_path"],"additionalProperties":false}`)}},
		{Type: "function", Function: provider.ToolFunction{Name: ToolCommand, Description: "Declarative fs_ls listing; no shell scripting.", Parameters: schema(`{"type":"object","properties":{"command":{"type":"string","minLength":1}},"required":["command"],"additionalProperties":false}`)}},
	}
}

func Names() []string {
	return []string{ToolRead, ToolEdit, ToolWrite, ToolGrep, ToolGlob, ToolCommand}
}

type Call struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type Lowering struct {
	Name     string         `json:"name"`
	Operator string         `json:"operator"`
	Args     map[string]any `json:"args"`
	Command  string         `json:"command,omitempty"`
}

func Lower(call Call) (Lowering, error) {
	name := normalizeName(call.Name)
	if name == "" {
		return Lowering{}, fmt.Errorf("%w: unknown tool %q", ErrInvalidCall, call.Name)
	}
	args, err := decodeArgs(call.Arguments)
	if err != nil {
		return Lowering{}, err
	}
	out := Lowering{Name: name, Args: args}
	if err := checkKeys(name, args); err != nil {
		return Lowering{}, err
	}
	switch name {
	case ToolRead:
		if err := lowerRead(args, &out); err != nil {
			return Lowering{}, err
		}
	case ToolEdit:
		if err := requireString(args, "path"); err != nil {
			return Lowering{}, err
		}
		old, err := requiredString(args, "old_string")
		if err != nil {
			return Lowering{}, err
		}
		if old == "" {
			return Lowering{}, fmt.Errorf("%w: old_string must not be empty", ErrInvalidCall)
		}
		if _, err := requiredString(args, "new_string"); err != nil {
			return Lowering{}, err
		}
		replacements, err := optionalInt(args, "expected_replacements", 1, 1, maxExpectedReplacements)
		if err != nil {
			return Lowering{}, err
		}
		out.Args["expected_replacements"] = replacements
		out.Operator = "fs_sed"
	case ToolWrite:
		if err := requireString(args, "path"); err != nil {
			return Lowering{}, err
		}
		if _, err := requiredString(args, "content"); err != nil {
			return Lowering{}, err
		}
		out.Operator = "fs_tee"
	case ToolGrep:
		pattern, err := requiredString(args, "pattern")
		if err != nil {
			return Lowering{}, err
		}
		if pattern == "" {
			return Lowering{}, fmt.Errorf("%w: pattern must not be empty", ErrInvalidCall)
		}
		if value, ok := args["path_prefix"]; ok {
			if _, ok := value.(string); !ok {
				return Lowering{}, fmt.Errorf("%w: path_prefix must be string", ErrInvalidCall)
			}
		}
		if value, ok := args["literal"]; ok {
			if _, ok := value.(bool); !ok {
				return Lowering{}, fmt.Errorf("%w: literal must be boolean", ErrInvalidCall)
			}
		}
		out.Operator = "fs_grep"
	case ToolGlob:
		if _, ok := args["dir_path"].(string); !ok {
			return Lowering{}, fmt.Errorf("%w: dir_path is required", ErrInvalidCall)
		}
		if _, err := optionalInt(args, "max_depth", maxDepthUnbounded, 0, maxDepthUnbounded); err != nil {
			return Lowering{}, err
		}
		out.Operator = "fs_find"
	case ToolCommand:
		command, err := requiredString(args, "command")
		if err != nil {
			return Lowering{}, err
		}
		if strings.TrimSpace(command) == "" {
			return Lowering{}, fmt.Errorf("%w: command must not be empty", ErrInvalidCall)
		}
		if err := validateCommand(command); err != nil {
			return Lowering{}, err
		}
		out.Command = command
		out.Operator = "command"
	}
	return out, nil
}

func lowerRead(args map[string]any, out *Lowering) error {
	if err := requireString(args, "path"); err != nil {
		return err
	}
	start, err := optionalInt(args, "start_line", 1, 1, maxLineNumber)
	if err != nil {
		return err
	}
	end, err := optionalInt(args, "end_line", start+readWindowSpan, 1, maxLineNumber)
	if err != nil {
		return err
	}
	if end < start || end-start+1 > 2000 {
		return fmt.Errorf("%w: invalid line window", ErrInvalidCall)
	}
	out.Operator = "fs_sed_r"
	out.Args["start_line"] = start
	out.Args["end_line"] = end
	return nil
}

func ValidateCall(call Call) error { _, err := Lower(call); return err }

func normalizeName(name string) string {
	switch name {
	case ToolRead, ToolEdit, ToolWrite, ToolGrep, ToolGlob, ToolCommand:
		return name
	case AliasStringReplace:
		return ToolEdit
	case AliasLs:
		return ToolGlob
	default:
		return ""
	}
}

func decodeArgs(raw json.RawMessage) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = json.RawMessage(`{}`)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var args map[string]any
	if err := decoder.Decode(&args); err != nil {
		return nil, fmt.Errorf("%w: arguments: %w", ErrInvalidCall, err)
	}
	if args == nil {
		return nil, fmt.Errorf("%w: arguments must be an object", ErrInvalidCall)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing arguments", ErrInvalidCall)
	}
	return args, nil
}

func checkKeys(name string, args map[string]any) error {
	allowed := map[string][]string{
		ToolRead:    {"path", "start_line", "end_line"},
		ToolEdit:    {"path", "old_string", "new_string", "expected_replacements"},
		ToolWrite:   {"path", "content"},
		ToolGrep:    {"pattern", "path_prefix", "literal"},
		ToolGlob:    {"dir_path", "pattern", "max_depth"},
		ToolCommand: {"command"},
	}
	keys, ok := allowed[name]
	if !ok {
		return fmt.Errorf("%w: unknown tool %q", ErrInvalidCall, name)
	}
	known := make(map[string]bool, len(keys))
	for _, key := range keys {
		known[key] = true
	}
	for key := range args {
		if !known[key] {
			return fmt.Errorf("%w: unknown argument %q", ErrInvalidCall, key)
		}
	}
	return nil
}

func requireString(args map[string]any, key string) error {
	value, err := requiredString(args, key)
	if err != nil {
		return err
	}
	if value == "" {
		return fmt.Errorf("%w: %s must not be empty", ErrInvalidCall, key)
	}
	return nil
}
func requiredString(args map[string]any, key string) (string, error) {
	value, ok := args[key].(string)
	if !ok {
		return "", fmt.Errorf("%w: %s is required", ErrInvalidCall, key)
	}
	return value, nil
}

func optionalInt(args map[string]any, key string, fallback, minimum, maximum int) (int, error) {
	raw, ok := args[key]
	if !ok {
		return fallback, nil
	}
	number, ok := raw.(json.Number)
	if !ok {
		return 0, fmt.Errorf("%w: %s must be integer", ErrInvalidCall, key)
	}
	value64, err := number.Int64()
	if err != nil {
		return 0, fmt.Errorf("%w: %s must be integer", ErrInvalidCall, key)
	}
	value := int(value64)
	if int64(value) != value64 || value < minimum || value > maximum {
		return 0, fmt.Errorf("%w: %s out of range", ErrInvalidCall, key)
	}
	return value, nil
}

func validateCommand(command string) error {
	if strings.ContainsAny(command, "\x00\r\n|<>$`&") {
		return fmt.Errorf("%w: command contains forbidden shell syntax", ErrInvalidCall)
	}

	if strings.Contains(command, "$(") || strings.Contains(command, "<(") || strings.Contains(command, ">(") {
		return fmt.Errorf("%w: command substitution refused", ErrInvalidCall)
	}
	return nil
}
