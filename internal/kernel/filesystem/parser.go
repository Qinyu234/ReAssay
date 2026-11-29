package filesystem

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxSourceBytes = 1 << 20

type Command struct {
	Name        string
	Line        int
	Raw         string
	Path        string
	SourcePath  string
	TargetPath  string
	Text        string
	Long        bool
	PreviousLen int64
}

type ParseError struct {
	Line    int
	Column  int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("workspace: line %d, column %d: %s", e.Line, e.Column, e.Message)
}

func parseErr(line, column int, format string, args ...any) *ParseError {
	return &ParseError{Line: line, Column: column, Message: fmt.Sprintf(format, args...)}
}

func Parse(source string) ([]Command, error) {
	if len(source) > maxSourceBytes {
		return nil, parseErr(1, 1, "source exceeds the 1 MiB limit")
	}
	if !utf8.ValidString(source) {
		return nil, parseErr(1, 1, "source is not valid UTF-8")
	}

	var commands []Command
	for index, rawLine := range strings.Split(source, "\n") {
		line := index + 1
		raw := strings.TrimSpace(rawLine)
		if raw == "" {
			continue
		}

		offset := len(rawLine) - len(strings.TrimLeftFunc(rawLine, unicode.IsSpace))
		if strings.HasPrefix(raw, "echo ") && (strings.Contains(raw, ">>") || strings.Contains(raw, " > ")) {
			command, err := parseEchoLine(raw, line, offset)
			if err != nil {
				return nil, err
			}
			commands = append(commands, command)
			continue
		}
		if command, handled, err := parseAliasLine(raw, line); handled {
			if err != nil {
				return nil, err
			}
			commands = append(commands, command)
			continue
		}
		tokens, err := lexLine(raw, line, offset)
		if err != nil {
			return nil, err
		}
		command, err := parseTokens(tokens, line, raw)
		if err != nil {
			return nil, err
		}
		commands = append(commands, command)
	}
	if len(commands) == 0 {
		return nil, parseErr(1, 1, "source contains no commands")
	}
	return commands, nil
}

type token struct {
	value     string
	column    int
	protected bool
}

func lexLine(line string, lineNo, columnOffset int) ([]token, error) {
	var tokens []token
	for i := 0; i < len(line); {
		if isSpace(line[i]) {
			i++
			continue
		}

		start := i
		protected := false
		var b strings.Builder
		for i < len(line) {
			c := line[i]
			if isSpace(c) {
				break
			}
			if c == '\'' || c == '"' {
				protected = true
				quote := c
				quoteColumn := i + 1 + columnOffset
				i++
				closed := false
				for i < len(line) {
					q := line[i]
					if q == quote {
						i++
						closed = true
						break
					}
					if q == '\\' {
						escapeColumn := i + 1 + columnOffset
						i++
						if i >= len(line) {
							return nil, parseErr(lineNo, escapeColumn, "unterminated escape sequence")
						}
						escaped := line[i]
						switch escaped {
						case 'n':
							b.WriteByte('\n')
						case 'r':
							b.WriteByte('\r')
						case 't':
							b.WriteByte('\t')
						case '\\', '"', '\'':
							b.WriteByte(escaped)
						default:
							return nil, parseErr(lineNo, escapeColumn, "unknown escape sequence \\%c", escaped)
						}
						i++
						continue
					}
					if q == 0 || (q < 0x20 && q != '\t' && q != '\r') {
						return nil, parseErr(lineNo, i+1+columnOffset, "invalid control character in quoted text")
					}
					b.WriteByte(q)
					i++
				}
				if !closed {
					return nil, parseErr(lineNo, quoteColumn, "unterminated quote")
				}
				continue
			}
			if c == '\\' {
				protected = true
				escapeColumn := i + 1 + columnOffset
				i++
				if i >= len(line) {
					return nil, parseErr(lineNo, escapeColumn, "trailing backslash")
				}
				escaped := line[i]
				if escaped == 0 || (escaped < 0x20 && escaped != '\t') {
					return nil, parseErr(lineNo, i+1+columnOffset, "invalid escaped character")
				}
				b.WriteByte(escaped)
				i++
				continue
			}
			if forbiddenOutsideQuote(c) {
				return nil, parseErr(lineNo, i+1+columnOffset, "character %q is not allowed outside quotes", c)
			}
			if c < 0x20 || c == 0x7f {
				return nil, parseErr(lineNo, i+1+columnOffset, "invalid control character")
			}
			b.WriteByte(c)
			i++
		}
		tokens = append(tokens, token{value: b.String(), column: start + 1 + columnOffset, protected: protected})
	}
	return tokens, nil
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t'
}

func forbiddenOutsideQuote(c byte) bool {
	switch c {
	case '|', '>', '<', '&', ';', '`', '$', '%', '*', '?', '[', ']',
		'(', ')', '{', '}', '!', '#', '~':
		return true
	default:
		return false
	}
}

func parseTokens(tokens []token, line int, raw string) (Command, error) {
	name := tokens[0].value
	command := Command{Name: name, Line: line, Raw: raw}

	switch name {
	case "ls":
		pathToken, long, err := parseLsArgs(tokens, line)
		if err != nil {
			return Command{}, err
		}
		command.Long = long
		command.Path, err = pathArg(pathToken, line)
		if err != nil {
			return Command{}, err
		}

	case "cat", "stat", "mkdir", "rm":
		if err := expectCount(tokens, line, 2); err != nil {
			return Command{}, err
		}
		path, err := pathArg(tokens[1], line)
		if err != nil {
			return Command{}, err
		}
		command.Path = path

	case "write", "append":
		if err := expectCount(tokens, line, 4); err != nil {
			return Command{}, err
		}
		pathToken, textToken, err := parseTextArgs(tokens, line)
		if err != nil {
			return Command{}, err
		}
		path, err := pathArg(pathToken, line)
		if err != nil {
			return Command{}, err
		}
		text := textToken.value
		if strings.IndexByte(text, 0) >= 0 {
			return Command{}, parseErr(line, textToken.column, "text must not contain NUL")
		}
		if name == "append" && text == "" {
			return Command{}, parseErr(line, textToken.column, "append text must not be empty")
		}
		command.Path = path
		command.Text = text

	case "mv", "cp":
		if err := expectCount(tokens, line, 3); err != nil {
			return Command{}, err
		}
		source, err := pathArg(tokens[1], line)
		if err != nil {
			return Command{}, err
		}
		target, err := pathArg(tokens[2], line)
		if err != nil {
			return Command{}, err
		}
		command.SourcePath = source
		command.TargetPath = target

	case "tee":
		if err := expectCount(tokens, line, 4); err != nil {
			return Command{}, err
		}
		pathToken, textToken, err := parseTextArgs(tokens, line)
		if err != nil {
			return Command{}, err
		}
		path, err := pathArg(pathToken, line)
		if err != nil {
			return Command{}, err
		}
		command.Path = path
		command.Text = textToken.value

	case "sed":
		return parseSedTokens(tokens, line, raw)

	default:
		return Command{}, parseErr(line, tokens[0].column, "unknown command %q", name)
	}
	return command, nil
}

func parseLsArgs(tokens []token, line int) (path token, long bool, err error) {
	switch len(tokens) {
	case 2:
		if tokens[1].value == "--long" {
			return token{}, false, parseErr(line, tokens[1].column, "--long requires a path")
		}
		return tokens[1], false, nil
	case 3:
		switch {
		case tokens[1].value == "--long" && tokens[2].value != "--long":
			return tokens[2], true, nil
		case tokens[2].value == "--long" && tokens[1].value != "--long":
			return tokens[1], true, nil
		default:
			return token{}, false, wrongArity(tokens, line, 2)
		}
	default:
		return token{}, false, wrongArity(tokens, line, 2)
	}
}

func parseTextArgs(tokens []token, line int) (path, text token, err error) {
	switch {
	case tokens[1].value == "--text":
		path, text = tokens[3], tokens[2]
	case tokens[2].value == "--text":
		path, text = tokens[1], tokens[3]
	default:
		return token{}, token{}, parseErr(line, tokens[2].column, "expected --text, got %q", tokens[2].value)
	}
	if text.value == "--text" && !text.protected {
		return token{}, token{}, parseErr(line, text.column, "duplicate --text flag")
	}
	return path, text, nil
}

func expectCount(tokens []token, line, want int) error {
	if len(tokens) != want {
		return wrongArity(tokens, line, want)
	}
	return nil
}

func wrongArity(tokens []token, line, want int) error {
	column := tokens[len(tokens)-1].column
	if len(tokens) > want {
		column = tokens[want].column
	}
	return parseErr(line, column, "wrong number of arguments for %q", tokens[0].value)
}

func pathArg(tok token, line int) (string, error) {
	if strings.HasPrefix(tok.value, "-") {
		return "", parseErr(line, tok.column, "unknown flag %q", tok.value)
	}
	if err := validatePath(tok.value, line, tok.column); err != nil {
		return "", err
	}
	return tok.value, nil
}

func validatePath(path string, line, column int) error {
	if path == "" {
		return parseErr(line, column, "path must not be empty")
	}
	if strings.IndexByte(path, 0) >= 0 {
		return parseErr(line, column, "path must not contain NUL")
	}
	if strings.Contains(path, "\\") {
		return parseErr(line, column, "path must use forward slashes")
	}
	if strings.HasPrefix(path, "/") {
		return parseErr(line, column, "path must not be absolute")
	}
	if strings.HasSuffix(path, "/") {
		return parseErr(line, column, "path must not end with a slash")
	}
	if len(path) >= 2 && isASCIILetter(path[0]) && path[1] == ':' {
		return parseErr(line, column, "path must not contain a volume name")
	}
	for _, component := range strings.Split(path, "/") {
		if component == "" || component == "." || component == ".." {
			return parseErr(line, column, "path contains an invalid component %q", component)
		}
		if reservedDeviceName(component) {
			return parseErr(line, column, "path uses a reserved device name %q", component)
		}
		for i := 0; i < len(component); i++ {
			c := component[i]
			if forbiddenPathChar(c) {
				return parseErr(line, column, "path contains forbidden character %q", c)
			}
			if c < 0x20 || c == 0x7f {
				return parseErr(line, column, "path contains a control character")
			}
		}
	}
	if !filepath.IsLocal(filepath.FromSlash(path)) {
		return parseErr(line, column, "path is not local to the workspace root")
	}
	return nil
}

func isASCIILetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func reservedDeviceName(component string) bool {
	name := component
	if dot := strings.IndexByte(name, '.'); dot >= 0 {
		name = name[:dot]
	}
	name = strings.ToUpper(name)
	switch name {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(name) == 4 {
		if prefix := name[:3]; prefix == "COM" || prefix == "LPT" {
			return name[3] >= '1' && name[3] <= '9'
		}
	}
	return false
}

func forbiddenPathChar(c byte) bool {
	switch c {
	case '|', '>', '<', '&', ';', '`', '$', '%', '*', '?', '[', ']',
		'(', ')', '{', '}', '!', '#', '~', ':':
		return true
	default:
		return false
	}
}
