package workspace

import (
	"encoding/json"
	"fmt"
	"strings"
)

func isExtendedWorkspaceCommand(cmd Command) bool {
	return strings.HasPrefix(cmd.Raw, "sed -i ") || strings.HasPrefix(cmd.Raw, "truncate ")
}

func applyExtendedWorkspace(h *host, cmd Command) (json.RawMessage, PathState, error) {
	switch {
	case strings.HasPrefix(cmd.Raw, "sed -i "):
		if cmd.SourcePath == "" {
			return nil, PathState{}, fmt.Errorf("%w: sed pattern must not be empty", ErrInvalidCommand)
		}
		data, err := h.readFileBytes(cmd.Path)
		if err != nil {
			return nil, PathState{}, err
		}
		updated := strings.ReplaceAll(string(data), cmd.SourcePath, cmd.TargetPath)
		info, err := h.lstatSafe(cmd.Path)
		if err != nil {
			return nil, PathState{}, err
		}
		mode := defaultFileMode
		if info != nil {
			mode = uint32(info.Mode().Perm())
		}
		if err := h.writeReplacement(cmd.Path, []byte(updated), mode); err != nil {
			return nil, PathState{}, err
		}
		state, err := h.fingerprint(cmd.Path)
		if err != nil {
			return nil, PathState{}, err
		}
		raw, err := jsonResult(mutationResult{Path: cmd.Path, Bytes: int64(len(updated))})
		return raw, state, err
	case strings.HasPrefix(cmd.Raw, "truncate "):
		if cmd.PreviousLen < 0 {
			return nil, PathState{}, fmt.Errorf("%w: negative truncate length", ErrInvalidCommand)
		}
		if err := h.truncateTo(cmd.Path, cmd.PreviousLen); err != nil {
			return nil, PathState{}, err
		}
		state, err := h.fingerprint(cmd.Path)
		if err != nil {
			return nil, PathState{}, err
		}
		raw, err := jsonResult(mutationResult{Path: cmd.Path, Bytes: cmd.PreviousLen})
		return raw, state, err
	default:
		return h.apply(cmd)
	}
}
