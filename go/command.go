package main

import (
	"fmt"
	"sort"
	"strings"
)

// An instruction is text: `<prefix> <path> [args] [@key=value]`. This file is the
// only place that turns that text back into a call.
//
// The forward direction (a person or a planner writing a command) and the
// backward direction (a recorded inverse being replayed) share this parser. That
// is what makes rule 2 of the capability contract checkable: an inverse is not a
// private record format beside the grammar, it is a sentence in the grammar.
//
// Two consequences worth stating plainly:
//
//   - Text that cannot be parsed back was never a legal instruction.
//   - `@key=value` is reserved, so an argument that begins with `@` has no
//     spelling. Content that needs that shape goes through a content address,
//     which is hexadecimal and always fits.
//
// There is exactly one prefix-to-manifest rule: the manifest whose id is
// `<prefix>@<version>`. Version aliases (`tool.fs_write@v1`) exist so a client
// may use another name for the same capability, but the inverse always speaks
// the canonical one, so a replay never has to wonder which alias was meant.

// Instruction is one parsed command.
type Instruction struct {
	Capability string            // the capability the prefix speaks
	Manifest   string            // the canonical manifest that owns the prefix
	Args       []string          // positional arguments, prefix removed
	Meta       map[string]string // @key=value flags
}

// ParseInstruction turns command text into a call. It is pure: it resolves the
// prefix through the registry but authorizes nothing and runs nothing.
func (s *Server) ParseInstruction(text string) (Instruction, error) {
	fields, err := splitCommand(text)
	if err != nil {
		return Instruction{}, err
	}
	if len(fields) == 0 {
		return Instruction{}, fmt.Errorf("%w: empty instruction", ErrBadInstruction)
	}
	manifest, err := s.manifestForPrefix(fields[0])
	if err != nil {
		return Instruction{}, err
	}
	cap, err := CapabilityFor(manifest.Body.Impl)
	if err != nil {
		return Instruction{}, err
	}
	inst := Instruction{
		Capability: cap.Name,
		Manifest:   manifest.ID,
		Meta:       map[string]string{},
	}
	for _, field := range fields[1:] {
		if name, value, ok := cutMeta(field); ok {
			inst.Meta[name] = value
			continue
		}
		inst.Args = append(inst.Args, field)
	}
	return inst, nil
}

// ErrBadInstruction means the text is not a command in this grammar. It is a
// rejected request, not a failed call: nothing was authorized, nothing ran.
var ErrBadInstruction = fmt.Errorf("bad_instruction")

// cutMeta splits `@key=value`. A field without both parts is positional.
func cutMeta(field string) (string, string, bool) {
	if !strings.HasPrefix(field, "@") {
		return "", "", false
	}
	name, value, ok := strings.Cut(field[1:], "=")
	if !ok || name == "" {
		return "", "", false
	}
	return name, value, true
}

// manifestForPrefix finds the canonical manifest that speaks a command prefix.
// Ties are broken by shortest id, then lexicographically, so the answer does not
// depend on map iteration: `read` resolves to the baseline arm `read@v1` every
// time, not to whichever arm the loop happened to reach first.
func (s *Server) manifestForPrefix(prefix string) (Manifest, error) {
	all, err := s.Registry.All()
	if err != nil {
		return Manifest{}, err
	}
	var candidates []Manifest
	for _, m := range all {
		if m.Tombstone || !strings.HasPrefix(m.ID, prefix+"@") {
			continue
		}
		cap, err := CapabilityFor(m.Body.Impl)
		if err != nil || cap.Prefix != prefix {
			continue
		}
		candidates = append(candidates, m)
	}
	if len(candidates) == 0 {
		return Manifest{}, fmt.Errorf("%w: no manifest speaks %q (known prefixes: %s)",
			ErrBadInstruction, prefix, strings.Join(s.commandPrefixes(), ", "))
	}
	sort.Slice(candidates, func(i, j int) bool {
		if len(candidates[i].ID) != len(candidates[j].ID) {
			return len(candidates[i].ID) < len(candidates[j].ID)
		}
		return candidates[i].ID < candidates[j].ID
	})
	return candidates[0], nil
}

// commandPrefixes lists the words this build can start an instruction with.
func (s *Server) commandPrefixes() []string {
	all, err := s.Registry.All()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	for _, m := range all {
		if m.Tombstone {
			continue
		}
		cap, err := CapabilityFor(m.Body.Impl)
		if err != nil {
			continue
		}
		seen[cap.Prefix] = true
	}
	out := make([]string, 0, len(seen))
	for prefix := range seen {
		out = append(out, prefix)
	}
	sort.Strings(out)
	return out
}

// runInstructionOnActor parses recorded command text and runs it through the
// executor. It is for callers already on the writer: one attempt, no backoff, and
// the call is concluded here because no retry loop will do it.
func (s *Server) runInstructionOnActor(command, origin string) (Outcome, error) {
	inst, err := s.ParseInstruction(command)
	if err != nil {
		return Outcome{}, err
	}
	inv := Invocation{
		User:       "local",
		Capability: inst.Capability,
		Manifest:   inst.Manifest,
		Origin:     origin,
	}
	if len(inst.Args) > 0 {
		inv.Paths = []string{inst.Args[0]}
	}
	out := s.invokeOnActor(inv, command, inst.Args, inst.Meta)
	if !out.Permitted() {
		_ = s.closeCallOnActor(inv, out, 1, 0)
	}
	return out, nil
}

// splitCommand tokenises an instruction: whitespace separated, with a quoted
// argument unescaped. An empty quoted argument stays an argument, because
// `edit p 1 1 ""` deletes a line and dropping the "" would ask for something else.
func splitCommand(command string) ([]string, error) {
	var out []string
	var current strings.Builder
	var quote rune
	escaped := false
	for _, r := range command {
		switch {
		case escaped:
			switch r {
			case 'n':
				current.WriteByte('\n')
			case 't':
				current.WriteByte('\t')
			default:
				current.WriteRune(r)
			}
			escaped = false
		case quote != 0:
			switch r {
			case '\\':
				escaped = true
			case quote:
				quote = 0
				out = append(out, current.String())
				current.Reset()
			default:
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '\\':
			// A backslash escapes everywhere, not only inside quotes: the writer
			// of a command and the writer of an inverse then follow one rule.
			escaped = true
		case r == ' ' || r == '\t':
			if current.Len() > 0 {
				out = append(out, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("%w: unterminated quote", ErrBadInstruction)
	}
	if escaped {
		return nil, fmt.Errorf("%w: trailing backslash", ErrBadInstruction)
	}
	if current.Len() > 0 {
		out = append(out, current.String())
	}
	return out, nil
}
