package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A capability is one registered atomic tool. The shape is ported from the
// Python kernel's tools/base.py, which stated two hard rules worth keeping:
//
//  1. A capability that changes the world must declare how to undo it. A
//     missing inverse is a registration failure, not a gap discovered at
//     rollout time.
//  2. The inverse is a command text in the same grammar as the forward
//     command, so it can be read, replayed and authorized again. It is not a
//     private record format.
//
// Rule 2 is why Inverse returns text rather than a diff: a diff can only be
// applied by this binary, while a command can go back through the executor that
// authorized the original.

// Permission is the three-class permission. There are only three by design;
// anything finer is scope, which the grant carries separately.
type Permission string

const (
	PermRead    Permission = "read"
	PermWrite   Permission = "write"
	PermExecute Permission = "execute"
)

// CapClass is the registration boundary of a capability, not a permission.
// Internal capabilities are reachable through the instruction grammar; external
// entities have effects outside the world and are registered separately.
type CapClass string

const (
	ClassInternal CapClass = "internal"
	ClassExternal CapClass = "external"
)

func (c CapClass) Valid() bool { return c == ClassInternal || c == ClassExternal }

// Arg is one named argument of a translated instruction.
type Arg struct {
	Name  string
	Value string
}

// Request is an instruction translated into the form the kernel acts on.
type Request struct {
	Target string
	Args   []Arg
}

// Get returns the named argument, or "" when absent.
func (r Request) Get(name string) string {
	for _, arg := range r.Args {
		if arg.Name == name {
			return arg.Value
		}
	}
	return ""
}

// Has reports whether the named argument was supplied at all.
func (r Request) Has(name string) bool {
	for _, arg := range r.Args {
		if arg.Name == name {
			return true
		}
	}
	return false
}

// Job is one translated request together with the world it acts on.
type Job struct {
	Request Request
	World   map[string]string // path -> blob id, the committed world
	Deleted map[string]string // path -> blob id, for paths currently tombstoned
	Store   *Store
	// Module is the module this capability belongs to. A capability that needs
	// something only its own module can do (run a process in the root, say) type
	// asserts it here; the center passes the interface and stays ignorant.
	Module Module
}

// Text decodes a committed blob as text. ok is false when the path is absent;
// an absent path and an empty file are different facts.
func (j Job) Text(path string) (text string, ok bool, err error) {
	blob, ok := j.World[path]
	if !ok {
		return "", false, nil
	}
	body, err := j.Store.Get(blob)
	if err != nil {
		return "", false, err
	}
	return string(body), true, nil
}

// Tombstone returns the blob a deleted path keeps in history. Undoing a delete
// must lift that tombstone rather than write the bytes back, otherwise the
// restored path carries a deletion record that was never there.
func (j Job) Tombstone(path string) (string, bool) {
	blob, ok := j.Deleted[path]
	return blob, ok
}

// CheckTombstone refuses to reuse a name that was deleted. A delete leaves the
// content recoverable, so quietly creating something new under that name would
// erase the only signal that it used to hold something else. The caller must
// either restore it or say explicitly that it is replacing it.
func (j Job) CheckTombstone(path string, override bool) error {
	blob, ok := j.Tombstone(path)
	if !ok || override {
		return nil
	}
	return CapError{
		Code: CodeTombstoned,
		Message: fmt.Sprintf(
			"%s was deleted; its content is still recoverable as %s — "+
				"use restore_path %s to bring it back, or pass @over_tombstone=true to replace it deliberately",
			path, ShortID(blob), path),
	}
}

// CapError is a refusal with a stable, machine-readable code. It is not a
// denial: nothing was authorized and nothing happened.
type CapError struct {
	Code    string
	Message string
}

func (e CapError) Error() string { return e.Code + ": " + e.Message }

// Kind is the class the executor records: a refusal is a type, and the sentence
// beside it is for whoever reads the trace.
func (e CapError) Kind() string { return e.Code }

const (
	CodeTombstoned = "tombstoned"
	// CodeOverTombstoneArg is the flag that turns the tombstone refusal into an
	// explicit replacement.
	CodeOverTombstoneArg = "over_tombstone"
)

// overTombstone reads the explicit replacement flag from a request.
func overTombstone(r Request) (bool, error) {
	if !r.Has(CodeOverTombstoneArg) {
		return false, nil
	}
	return Flag(map[string]string{CodeOverTombstoneArg: r.Get(CodeOverTombstoneArg)}, CodeOverTombstoneArg, false)
}

// Mutation is what an invocation actually did, which is what the inverse is
// built from. It is deliberately not "what the command said": the same
// `write p "x"` has a different inverse on an empty file than on an old one,
// and `copy_path a b` depends on whether b had bytes before.
type Mutation struct {
	Path string
	Args []Arg

	Before     string // text before; meaningful only when BeforeBlob != ""
	After      string
	BeforeBlob string // "" means the path did not exist
	AfterBlob  string // "" means the path no longer exists

	DestPath       string // second path, for copy_path / move_path
	DestBefore     string
	DestAfter      string
	DestBeforeBlob string
	DestAfterBlob  string
}

// Existed reports whether the primary path had bytes before this mutation.
func (m Mutation) Existed() bool { return m.BeforeBlob != "" }

// CapResult is what a capability produced.
type CapResult struct {
	Mutation Mutation
	Changes  []Change // world changes in frame form
	Backward string   // inverse command text; "" means nothing to undo
	Out      []byte   // observation payload for read-only capabilities
}

// Capability is one entry in the closed table. Fields are records, not
// setters: adding a capability means adding a registration, not editing this.
type Capability struct {
	Prefix     string
	Tool       string // name shown to a planner; need not equal Prefix
	Permission Permission
	Name       string // capability name authorization matches on
	Mutates    bool
	Observes   bool
	// External means the effect leaves this process. Such a capability cannot be
	// re-driven after a conflict, because driving it twice would apply it twice:
	// the broker records the conflict and stops instead.
	External bool
	// Class says which fs API boundary this registration belongs to. It is
	// derived from External when omitted, so the two can never disagree.
	Class CapClass
	// AuthRef is the formal identity of an external entity, recorded with the
	// call. It is a label, not a credential this process verifies over a network:
	// network verification has no place in a reproducible trace.
	AuthRef string
	// Meta names the @flags this capability reads: a literal name, or a glob
	// matched by path.Match (`from[0-9]*`). The text door refuses a flag that is
	// not declared here, so a misspelt flag is a rejected request rather than an
	// instruction that quietly means something else.
	Meta    []string
	Summary string

	Translate func(args []string, meta map[string]string) (Request, error)
	Exec      func(j Job) (CapResult, error)
	Inverse   func(m Mutation) (string, error)
	// Targets names the world keys an invocation will touch, before it runs. The
	// scope check happens before authorization, so a capability that reaches two
	// keys (a move, a copy) has to say so; otherwise its destination would never be
	// checked against the grant. Nil means "just Request.Target".
	Targets func(Request) []string

	// Transform is the pure part of an observer: given bytes, return the bytes
	// this version of the capability reports. The AB path needs it because a
	// swap compares two versions over one fixed input, without a world.
	Transform func(in []byte) []byte
}

// declared keeps the names this build knows but cannot run yet, with the reason.
// Refusing by name is better than pretending the manifest does not exist.
var declared = map[string]string{
	"http": "no outbound network fetch in this build — use model (Network event) or register later",
	"ui":   "the UI is a client, not a capability",
}

// ErrNoImpl means a manifest names an implementation this binary does not
// carry. It is a loud refusal, not a silent fallback: a capability that cannot
// run must not look runnable.
var ErrNoImpl = fmt.Errorf("no_implementation")

// ErrNoManifest means the registry does not know this id at all — nothing was
// ever registered under that name. It is a different fact from ErrNoImpl: there
// the name exists and the code does not, here the name does not exist either.
var ErrNoManifest = fmt.Errorf("no_manifest")

// capabilityTable is the closed set of atoms. A manifest's Body.Impl names one
// of these, and nothing else may name code.
var capabilityTable = map[string]*Capability{}

func registerCapability(impl string, c *Capability) {
	if _, dup := capabilityTable[impl]; dup {
		panic("capability registered twice: " + impl)
	}
	// Rule 1: a world-changing capability must declare its inverse at
	// registration time, so a forgotten undo is a startup failure.
	if c.Mutates && c.Inverse == nil {
		panic("mutating capability without an inverse: " + impl)
	}
	if c.Translate == nil {
		panic("capability without a translator: " + impl)
	}
	if c.Class == "" {
		if c.External {
			c.Class = ClassExternal
		} else {
			c.Class = ClassInternal
		}
	}
	if !c.Class.Valid() {
		panic("capability with unknown class: " + impl)
	}
	if c.External != (c.Class == ClassExternal) {
		panic("capability class disagrees with External flag: " + impl)
	}
	if c.Class == ClassExternal && strings.TrimSpace(c.AuthRef) == "" {
		panic("external capability without an identity: " + impl)
	}
	if c.Class == ClassInternal && c.AuthRef != "" {
		panic("internal capability must not carry an external identity: " + impl)
	}
	// @manifest is the call's, not the tool's: a capability that declared it would
	// be claiming a flag the parser consumes before the capability ever runs.
	for _, name := range c.Meta {
		if name == MetaManifest {
			panic("capability declares the reserved flag @manifest: " + impl)
		}
	}
	// The inverse belongs to the module that owns the capability. It is invoked
	// here, at the only point where a result exists, and its text travels in the
	// result: the center records that text, it never builds or calls the undo.
	// The field stays as the registration declaration the startup rule checks.
	if inverse := c.Inverse; inverse != nil {
		exec := c.Exec
		c.Exec = func(j Job) (CapResult, error) {
			result, err := exec(j)
			if err != nil || len(result.Changes) == 0 {
				return result, err
			}
			text, err := inverse(result.Mutation)
			if err != nil {
				return CapResult{}, err
			}
			result.Backward = text
			return result, nil
		}
	}
	capabilityTable[impl] = c
}

// targets is the declared target list, with the one-key default.
func (c *Capability) targets(r Request) []string {
	if c.Targets != nil {
		return c.Targets(r)
	}
	if r.Target == "" {
		return nil
	}
	return []string{r.Target}
}

// CapabilityFor resolves an impl name from the closed table.
func CapabilityFor(impl string) (*Capability, error) {
	if c, ok := capabilityTable[impl]; ok {
		return c, nil
	}
	if why, ok := declared[impl]; ok {
		return nil, fmt.Errorf("%w: %q is declared but not runnable — %s", ErrNoImpl, impl, why)
	}
	return nil, fmt.Errorf("%w: %q is not in the capability table", ErrNoImpl, impl)
}

// ---------------------------------------------------------------- 指令文法

var lineRe = regexp.MustCompile(`^[0-9]+$`)

var trueWords = map[string]bool{"true": true, "1": true, "yes": true}
var falseWords = map[string]bool{"false": true, "0": true, "no": true}

// IsLine reports whether a positional argument is a bare number, which is how
// `edit` tells its two forms apart.
func IsLine(value string) bool { return lineRe.MatchString(value) }

// Flag reads a boolean meta value. Only the whitelisted spellings are accepted:
// a typo is a rejected request, not a silent false.
func Flag(meta map[string]string, name string, def bool) (bool, error) {
	raw, ok := meta[name]
	if !ok {
		return def, nil
	}
	lowered := strings.ToLower(raw)
	if trueWords[lowered] {
		return true, nil
	}
	if falseWords[lowered] {
		return false, nil
	}
	return false, fmt.Errorf("@%s must be true or false, got %q", name, raw)
}

// LineNumber reads a 1-based line number.
func LineNumber(value, what string) (int, error) {
	if !IsLine(value) {
		return 0, fmt.Errorf("%s must be a line number (1-based), got %q", what, value)
	}
	return strconv.Atoi(value)
}

// QuoteArgument writes a value as one argument of the command grammar. Both
// quote styles are tried; a value containing both has no container in the
// grammar, which is reported rather than silently degraded.
func QuoteArgument(value string) (string, error) {
	escaped := strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`).Replace(value)
	if !strings.Contains(escaped, `"`) {
		return `"` + escaped + `"`, nil
	}
	if !strings.Contains(escaped, `'`) {
		return `'` + escaped + `'`, nil
	}
	return "", fmt.Errorf("%w: the text holds both quote styles; use write_blob with a content address", ErrInverse)
}

// SpanCommand builds the `edit` that replaces lines line..to (1-based,
// inclusive) with body. An empty body deletes the span.
func SpanCommand(path string, line, to int, body string) (string, error) {
	quoted, err := QuoteArgument(body)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("edit %s %d %d %s", path, line, to, quoted), nil
}

// ContentRestore builds the single command that puts an old text back. There is
// always an answer: when the grammar cannot carry the bytes, the command
// switches container to a content address, which is hexadecimal and always fits.
// A non-empty path restores the destination of a copy rather than the source.
func ContentRestore(m Mutation, path string) (string, error) {
	target := path
	if target == "" {
		target = m.Path
	}
	payload := m.Before
	blob := m.BeforeBlob
	if path != "" && path != m.Path {
		payload = m.DestBefore
		blob = m.DestBeforeBlob
	}
	if quoted, err := QuoteArgument(payload); err == nil {
		return "write " + target + " " + quoted, nil
	}
	if blob == "" {
		return "", fmt.Errorf("%w: %s: the text cannot be carried and there is no content address", ErrInverse, target)
	}
	return "write_blob " + target + " " + blob, nil
}

// ErrInverse means an inverse exists in principle but cannot be written as one
// command. It is a rejected request, not a partially applied change.
var ErrInverse = fmt.Errorf("inverse_not_expressible")
