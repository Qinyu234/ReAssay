package filesystem

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/access"
)

const echoMarker = "__REASSAY_APPEND__"

func parseEchoLine(raw string, line, offset int) (Command, error) {
	converted := raw
	if strings.Contains(raw, ">>") {
		converted = strings.Replace(raw, ">>", echoMarker, 1)
	} else {
		converted = strings.Replace(raw, " > ", " "+echoMarker+" ", 1)
	}
	tokens, err := lexLine(converted, line, offset)
	if err != nil {
		return Command{}, err
	}
	return parseEchoTokens(tokens, line, raw)
}

func parseEchoTokens(tokens []token, line int, raw string) (Command, error) {
	marker := -1
	for i, tok := range tokens {
		if tok.value == echoMarker {
			marker = i
			break
		}
	}
	if marker < 1 || marker > len(tokens)-2 {
		return Command{}, parseErr(line, tokens[0].column, "echo requires >> and a target path")
	}
	var pathToken token
	var textStart, textEnd int
	if marker == 1 {
		pathToken = tokens[2]
		textStart, textEnd = 3, len(tokens)
	} else {
		pathToken = tokens[len(tokens)-1]
		textStart, textEnd = 1, marker
	}
	path, err := pathArg(pathToken, line)
	if err != nil {
		return Command{}, err
	}
	var text strings.Builder
	for i := textStart; i < textEnd; i++ {
		if i > textStart {
			text.WriteByte(' ')
		}
		text.WriteString(tokens[i].value)
	}
	if text.Len() == 0 {
		return Command{}, parseErr(line, pathToken.column, "echo text must not be empty")
	}
	return Command{Name: "echo", Line: line, Raw: raw, Path: path, Text: text.String()}, nil
}

func parseSedTokens(tokens []token, line int, raw string) (Command, error) {
	if len(tokens) < 3 || tokens[1].value != "-i" {
		return Command{}, parseErr(line, tokens[0].column, "sed requires the -i flag")
	}
	command := Command{Name: "sed", Line: line, Raw: raw}
	if len(tokens) == 5 {
		path, err := pathArg(tokens[2], line)
		if err != nil {
			return Command{}, err
		}
		command.Path = path
		command.Text = tokens[3].value
		command.TargetPath = tokens[4].value
		return command, nil
	}
	if len(tokens) == 4 && strings.HasPrefix(tokens[2].value, "s/") {
		path, err := pathArg(tokens[3], line)
		if err != nil {
			return Command{}, err
		}
		old, replacement, ok := splitSubstitution(tokens[2].value)
		if !ok {
			return Command{}, parseErr(line, tokens[2].column, "sed requires a valid substitution")
		}
		command.Path = path
		command.Text = old
		command.TargetPath = replacement
		return command, nil
	}
	return Command{}, parseErr(line, tokens[len(tokens)-1].column, "wrong number of arguments for \"sed\"")
}

func splitSubstitution(raw string) (string, string, bool) {
	if !strings.HasPrefix(raw, "s/") || !strings.HasSuffix(raw, "/") || len(raw) < 4 {
		return "", "", false
	}
	body := raw[2 : len(raw)-1]
	parts := strings.SplitN(body, "/", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func parseTruncateTokens(tokens []token, line int, raw string) (Command, error) {
	if len(tokens) != 3 {
		return Command{}, parseErr(line, tokens[len(tokens)-1].column, "wrong number of arguments for \"truncate\"")
	}
	path, err := pathArg(tokens[1], line)
	if err != nil {
		return Command{}, err
	}
	size, err := strconv.ParseInt(tokens[2].value, 10, 64)
	if err != nil || size < 0 {
		return Command{}, parseErr(line, tokens[2].column, "truncate size must be a nonnegative integer")
	}
	return Command{Name: "truncate", Line: line, Raw: raw, Path: path, PreviousLen: size}, nil
}

func extendedAtomKind(name string) string {
	switch name {
	case "tee":
		return AtomKindWriteFile
	case "echo":
		return AtomKindAppendFile
	case "sed":
		return "sed_in_place"
	case "truncate":
		return "truncate"
	default:
		return ""
	}
}

func extendedCommandPaths(cmd Command) []string {
	if cmd.Name == "sed" {
		return []string{cmd.Path}
	}
	return []string{cmd.Path}
}

func prepareExtendedInverse(h *host, operationID, atomID string, cmd Command, before PathState) (Inverse, error) {
	primary := cmd.Path
	current, err := h.fingerprint(primary)
	if err != nil {
		return Inverse{}, err
	}
	if !statesEqual(current, before) {
		return Inverse{}, fmt.Errorf("%w: before state for %q is not current", ErrConflict, primary)
	}
	inverse := Inverse{TargetPath: primary, Before: current}
	switch cmd.Name {
	case "echo":
		if current.Kind != "file" {
			return Inverse{}, fmt.Errorf("%w: echo target %q is not a regular file", ErrPathUnsafe, primary)
		}
		if cmd.Text == "" {
			return Inverse{}, fmt.Errorf("%w: echo text must not be empty", ErrInvalidCommand)
		}
		if current.Size+int64(len(cmd.Text)) > maxFileBytes {
			return Inverse{}, fmt.Errorf("%w: echo result", ErrTooLarge)
		}
		digest, err := h.hashWithSuffix(primary, current.Size, []byte(cmd.Text))
		if err != nil {
			return Inverse{}, err
		}
		inverse.Kind = inverseTruncate
		inverse.PreviousLen = current.Size
		inverse.After = PathState{Exists: true, Kind: "file", Size: current.Size + int64(len(cmd.Text)), Mode: current.Mode, SHA256: digest}
	case "sed", "tee", "truncate":
		if current.Exists && current.Kind != "file" {
			return Inverse{}, fmt.Errorf("%w: target %q is not a regular file", ErrPathUnsafe, primary)
		}
		if err := h.ensureParent(primary); err != nil {
			return Inverse{}, err
		}
		mode := defaultFileMode
		if current.Kind == "file" {
			mode = current.Mode
			prior, err := h.readFileBytes(primary)
			if err != nil {
				return Inverse{}, err
			}
			rel := backupEvidenceRel(operationID, atomID)
			if err := h.writeEvidence(rel, prior); err != nil {
				return Inverse{}, err
			}
			inverse.Kind = inverseRestore
			inverse.Backup = rel
		} else {
			inverse.Kind = inverseRemove
		}
		data, err := extendedResultData(cmd, current)
		if err != nil {
			return Inverse{}, err
		}
		if int64(len(data)) > maxFileBytes {
			return Inverse{}, fmt.Errorf("%w: result", ErrTooLarge)
		}
		inverse.After = PathState{Exists: true, Kind: "file", Size: int64(len(data)), Mode: effectiveWorkspaceMode(mode, false), SHA256: sha256Hex(data)}
	default:
		return Inverse{}, fmt.Errorf("%w: %q has no inverse", ErrInvalidCommand, cmd.Name)
	}
	return inverse, nil
}

func extendedResultData(cmd Command, current PathState) ([]byte, error) {
	if cmd.Name != "sed" && cmd.Name != "tee" {
		if cmd.Name == "truncate" {
			if cmd.PreviousLen > maxFileBytes {
				return nil, fmt.Errorf("%w: truncate result", ErrTooLarge)
			}
			return make([]byte, cmd.PreviousLen), nil
		}
		return []byte(cmd.Text), nil
	}
	return []byte(cmd.Text), nil
}

func sedResultData(original []byte, oldText, replacement string, replaceAll bool) ([]byte, error) {
	if oldText == "" {
		return nil, fmt.Errorf("%w: sed pattern must not be empty", ErrInvalidCommand)
	}
	if !utf8.ValidString(oldText) || !utf8.ValidString(replacement) {
		return nil, fmt.Errorf("%w: sed text is not UTF-8", ErrInvalidCommand)
	}
	result := strings.Replace(string(original), oldText, replacement, -1)
	if !replaceAll {
		result = strings.Replace(string(original), oldText, replacement, 1)
	}
	return []byte(result), nil
}

func applyExtended(h *host, cmd Command) (json.RawMessage, PathState, error) {
	primary := cmd.Path
	switch cmd.Name {
	case "echo":
		count, err := h.doAppend(primary, cmd.Text)
		if err != nil {
			return nil, PathState{}, err
		}
		state, stateErr := h.fingerprint(primary)
		if stateErr != nil {
			return nil, PathState{}, stateErr
		}
		raw, err := jsonResult(mutationResult{Path: primary, Bytes: count})
		return raw, state, err
	case "tee":
		count, err := h.doWrite(primary, cmd.Text)
		if err != nil {
			return nil, PathState{}, err
		}
		state, stateErr := h.fingerprint(primary)
		if stateErr != nil {
			return nil, PathState{}, stateErr
		}
		raw, err := jsonResult(mutationResult{Path: primary, Bytes: count})
		return raw, state, err
	case "sed":
		data, err := h.readFileBytes(primary)
		if err != nil {
			return nil, PathState{}, err
		}
		updated, err := sedResultData(data, cmd.Text, cmd.TargetPath, true)
		if err != nil {
			return nil, PathState{}, err
		}
		info, err := h.lstatSafe(primary)
		if err != nil {
			return nil, PathState{}, err
		}
		mode := defaultFileMode
		if info != nil {
			mode = uint32(info.Mode().Perm())
		}
		if err := h.writeReplacement(primary, updated, mode); err != nil {
			return nil, PathState{}, err
		}
		state, stateErr := h.fingerprint(primary)
		if stateErr != nil {
			return nil, PathState{}, stateErr
		}
		raw, err := jsonResult(mutationResult{Path: primary, Bytes: int64(len(updated))})
		return raw, state, err
	case "truncate":
		if err := h.truncateTo(primary, cmd.PreviousLen); err != nil {
			return nil, PathState{}, err
		}
		state, stateErr := h.fingerprint(primary)
		if stateErr != nil {
			return nil, PathState{}, stateErr
		}
		raw, err := jsonResult(mutationResult{Path: primary, Bytes: cmd.PreviousLen})
		return raw, state, err
	default:
		return nil, PathState{}, fmt.Errorf("%w: %q", ErrInvalidCommand, cmd.Name)
	}
}

func guardExtendedPath(path string) error {
	if !access.GuardPath(path) {
		return fmt.Errorf("%w: path is outside the writable surface", ErrPathUnsafe)
	}
	return nil
}
