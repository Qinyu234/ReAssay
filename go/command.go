package main

import (
	"fmt"
	"path"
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
//
// A caller that wants a version other than the canonical one says so with
// `@manifest=<id>`. That flag is a resolution directive, not an argument: it is
// consumed here and never reaches the capability, so a tool cannot be told two
// different things about which version is running. It only picks among the
// manifests that already speak this word — it cannot move a call to another
// capability — and the grant check then decides whether that version is allowed.

// MetaManifest is the one flag every word accepts, because choosing a version is
// a property of the call, not of any single tool.
const MetaManifest = "manifest"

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
	args := make([]string, 0, len(fields)-1)
	meta := map[string]string{}
	for _, field := range fields[1:] {
		if name, value, ok := cutMeta(field); ok {
			if _, dup := meta[name]; dup {
				return Instruction{}, fmt.Errorf("%w: @%s is given twice", ErrBadInstruction, name)
			}
			meta[name] = value
			continue
		}
		args = append(args, field)
	}
	want, named := meta[MetaManifest]
	if named && want == "" {
		return Instruction{}, fmt.Errorf("%w: @manifest= needs a manifest id", ErrBadInstruction)
	}
	manifest, err := s.manifestNamed(fields[0], want)
	if err != nil {
		return Instruction{}, err
	}
	// The version is now the call's, so the flag has done its job. Leaving it in
	// Meta would let a capability read "manifest" as an argument it never declared.
	delete(meta, MetaManifest)
	cap, err := CapabilityFor(manifest.Body.Impl)
	if err != nil {
		return Instruction{}, err
	}
	return Instruction{
		Capability: cap.Name,
		Manifest:   manifest.ID,
		Args:       args,
		Meta:       meta,
	}, nil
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
	return s.manifestNamed(prefix, "")
}

// manifestNamed is manifestForPrefix with the caller allowed to choose among the
// versions that speak this word. An empty want is the canonical choice. A want
// that is not one of them is a misspelt instruction, not a denial: nothing about
// it can be authorized or recorded. The list it prints is the same list `help`
// advertises, so the two can never disagree about what exists.
func (s *Server) manifestNamed(prefix, want string) (Manifest, error) {
	candidates := s.manifestsFor(prefix)
	if len(candidates) == 0 {
		return Manifest{}, fmt.Errorf("%w: no manifest speaks %q (known prefixes: %s)",
			ErrBadInstruction, prefix, strings.Join(s.commandPrefixes(), ", "))
	}
	if want == "" {
		return candidates[0], nil
	}
	ids := make([]string, 0, len(candidates))
	for _, m := range candidates {
		if m.ID == want {
			return m, nil
		}
		ids = append(ids, m.ID)
	}
	return Manifest{}, fmt.Errorf("%w: %q is not a version of %q (this build has: %s)",
		ErrBadInstruction, want, prefix, strings.Join(ids, ", "))
}

// manifestsFor lists the manifests a word may resolve to, in the order
// manifestForPrefix picks from: shortest id first, then lexicographic. An alias
// whose own id starts with another word (`tool.fs_read@v1`) is not listed: the
// canonical rule only looks at `<prefix>@<version>`, so listing it would advertise
// a spelling nobody can type.
func (s *Server) manifestsFor(prefix string) []Manifest {
	all, err := s.Registry.All()
	if err != nil {
		return nil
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
	sort.Slice(candidates, func(i, j int) bool {
		if len(candidates[i].ID) != len(candidates[j].ID) {
			return len(candidates[i].ID) < len(candidates[j].ID)
		}
		return candidates[i].ID < candidates[j].ID
	})
	return candidates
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
	inst, err := s.Admit(command)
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

// ---------------------------------------------------------------- 门

// Limits on what may enter through the text door. They are small on purpose: an
// instruction that needs more than this is a program, and a document in an
// instruction is a few bytes, not a file — a file goes through a content address
// (`write_blob <path> <blob>`), which is hexadecimal and cannot go wrong.
const (
	maxInstructionBytes = 8 << 10
	maxInstructions     = 64
	maxFields           = 32
	maxMetaKeys         = 8
	maxWorldKey         = 255
)

// Admit is the door all instruction text goes through before the executor sees
// it, and it is the only door: a check written inside a handler is forgotten by
// the next handler, so the checks live here and both the HTTP entry point and the
// undo path call this function.
//
// It answers one question — may this text become a call at all? What it refuses
// was never a legal instruction: nothing was authorized, nothing ran, nothing is
// recorded. A refusal is therefore a rejected request (400), not a denial, which
// is history.
//
// The rule it enforces is not "the caller is hostile" but "the caller is not
// trusted to have sent something this build can actually mean": a misspelt flag,
// a control character, a path shaped like an escape, a batch of 10,000 steps.
func (s *Server) Admit(text string) (Instruction, error) {
	if err := checkText(text); err != nil {
		return Instruction{}, err
	}
	inst, err := s.ParseInstruction(text)
	if err != nil {
		return Instruction{}, err
	}
	if err := checkShape(inst); err != nil {
		return Instruction{}, err
	}
	if err := s.checkCall(inst); err != nil {
		return Instruction{}, err
	}
	return inst, nil
}

// checkText is the limit and the alphabet: how much there is, and whether it is
// text this grammar can hold.
func checkText(text string) error {
	if len(text) > maxInstructionBytes {
		return fmt.Errorf("%w: %d bytes, the limit is %d",
			ErrBadInstruction, len(text), maxInstructionBytes)
	}
	for _, r := range text {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf(
				"%w: control character %#x; write \\n or \\t, or send the bytes to write_blob",
				ErrBadInstruction, r)
		}
	}
	return nil
}

// checkShape is the count: a call with a hundred arguments is a program, and a
// program belongs in a plan file, not in one instruction.
func checkShape(inst Instruction) error {
	if len(inst.Args) > maxFields {
		return fmt.Errorf("%w: %d arguments, the limit is %d",
			ErrBadInstruction, len(inst.Args), maxFields)
	}
	if len(inst.Meta) > maxMetaKeys {
		return fmt.Errorf("%w: %d @flags, the limit is %d",
			ErrBadInstruction, len(inst.Meta), maxMetaKeys)
	}
	return nil
}

// checkCall is the part that needs the capability: which flags it actually reads,
// and which world keys the call will touch. Translation is repeated by the
// executor, and that is fine — it is pure, and the alternative is admitting text
// whose paths only get checked after the command record is already history.
func (s *Server) checkCall(inst Instruction) error {
	cap, err := s.resolve(inst.Manifest)
	if err != nil {
		return err
	}
	for _, name := range sortedKeys(inst.Meta) {
		if !metaAccepted(cap.Meta, name) {
			return fmt.Errorf("%w: %s takes no @%s (it accepts: %s)",
				ErrBadInstruction, cap.Prefix, name, orNone(cap.Meta))
		}
	}
	request, err := cap.Translate(inst.Args, inst.Meta)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBadInstruction, err)
	}
	for _, target := range cap.targets(request) {
		if err := checkWorldPath(target); err != nil {
			return fmt.Errorf("%w: %v", ErrBadInstruction, err)
		}
	}
	return nil
}

// metaAccepted reports whether a capability declared this flag. A declaration may
// be a glob (path.Match), because write takes an unbounded @from1..@fromN.
func metaAccepted(declared []string, name string) bool {
	for _, pattern := range declared {
		if ok, err := path.Match(pattern, name); err == nil && ok {
			return true
		}
	}
	return false
}

// orNone spells a capability's declared flags for a refusal, including the case
// where it takes none.
func orNone(names []string) string {
	if len(names) == 0 {
		return "no @flags"
	}
	return "@" + strings.Join(names, ", @")
}

// checkWorldPath refuses a key that could mean something outside the world. The
// world is a map rather than a directory, but the same string is handed to os
// functions when the world is written out and to a client that may read it as a
// path, so a key has to be safe under both readings.
//
// `.` is the root and is allowed: list_dir spells it that way.
func checkWorldPath(key string) error {
	if key == "" {
		return fmt.Errorf("empty path")
	}
	if key == "." {
		return nil
	}
	if len(key) > maxWorldKey {
		return fmt.Errorf("%q is %d bytes, the limit is %d", key, len(key), maxWorldKey)
	}
	if strings.HasPrefix(key, "/") || strings.Contains(key, "\\") {
		return fmt.Errorf("%q is not a world key: no absolute paths and no backslashes", key)
	}
	for _, seg := range strings.Split(key, "/") {
		switch {
		case seg == "":
			return fmt.Errorf("%q is not a world key: empty segment", key)
		case seg == "." || seg == "..":
			return fmt.Errorf("%q is not a world key: %q is relative", key, seg)
		case strings.HasPrefix(seg, "."):
			return fmt.Errorf("%q is not a world key: %q is hidden", key, seg)
		case strings.ContainsAny(seg, ":\x00*?\"<>|"):
			return fmt.Errorf("%q is not a world key: %q holds a character that is not portable", key, seg)
		}
	}
	return nil
}

// ---------------------------------------------------------------- help

// CommandDoc is the answer to `help`: how an instruction is spelled, and what
// this build can be asked to do. It is generated from the registry rather than
// written by hand, so a tool that cannot run cannot appear in it, and a tool that
// can run cannot be missing from it.
type CommandDoc struct {
	Grammar  string    `json:"grammar"`
	Reserved []string  `json:"reserved"`
	Tools    []ToolDoc `json:"tools"`
	// Contract is the fingerprint of this build's vocabulary (see Contract). It
	// describes the build, not the filter, so `help write` answers with the same
	// value as `help`.
	Contract string `json:"contract"`
}

// ToolDoc is one word a caller may start an instruction with.
type ToolDoc struct {
	Prefix     string   `json:"prefix"`
	Tool       string   `json:"tool"`
	Permission string   `json:"permission"`
	Mutates    bool     `json:"mutates"`
	Summary    string   `json:"summary"`
	Meta       []string `json:"meta"`
	Manifests  []string `json:"manifests"`
}

// CommandHelp builds the doc; prefix narrows it to one word, "" means all. An
// unknown prefix is refused with the list of known ones, which is the useful half
// of the answer to "what was I supposed to type?".
func (s *Server) CommandHelp(prefix string) (CommandDoc, error) {
	doc, err := s.commandDoc(prefix)
	if err != nil {
		return CommandDoc{}, err
	}
	doc.Contract = Contract()
	return doc, nil
}

// commandDoc is the doc without the stamp, so the contract can be computed from
// the pre-registry alone without recursing through CommandHelp.
func (s *Server) commandDoc(prefix string) (CommandDoc, error) {
	if prefix != "" {
		if _, err := s.manifestForPrefix(prefix); err != nil {
			return CommandDoc{}, err
		}
	}
	doc := CommandDoc{
		Grammar:  `<prefix> <path> [args] [@key=value] [@manifest=<id>] — quotes group, \n \t \\ escape, @manifest picks a version`,
		Reserved: []string{"help", "@manifest"},
		Tools:    []ToolDoc{},
	}
	for _, word := range s.commandPrefixes() {
		if prefix != "" && word != prefix {
			continue
		}
		// Describe the manifest the word actually resolves to, not whichever one
		// the registry happened to hand us first: three read arms share one word,
		// and their summaries are not interchangeable.
		canonical, err := s.manifestForPrefix(word)
		if err != nil {
			continue
		}
		c, err := CapabilityFor(canonical.Body.Impl)
		if err != nil {
			continue
		}
		ids := make([]string, 0, 1)
		for _, m := range s.manifestsFor(word) {
			ids = append(ids, m.ID)
		}
		doc.Tools = append(doc.Tools, ToolDoc{
			Prefix:     c.Prefix,
			Tool:       c.Tool,
			Permission: string(c.Permission),
			Mutates:    c.Mutates,
			Summary:    c.Summary,
			Meta:       append([]string{}, c.Meta...),
			Manifests:  ids,
		})
	}
	return doc, nil
}

// cutHelpWord recognises the one reserved word. `help` is not a capability and
// not a prefix: it is answered without authorizing, running or recording.
func cutHelpWord(text string) (prefix string, ok bool) {
	fields := strings.Fields(strings.TrimSpace(text))
	if len(fields) == 0 || len(fields) > 2 || fields[0] != "help" {
		return "", false
	}
	if len(fields) == 2 {
		return fields[1], true
	}
	return "", true
}
