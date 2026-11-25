package cases

import (
	"errors"
	"regexp"
	"time"
)

const (
	RunEnv       = "REASSAY_RUN_CASES"
	FixtureDir   = "testdata"
	LanguageRust = "rust"
	LanguageGo   = "go"
	LanguageTS   = "ts"
	LanguagePy   = "python"
	LanguageJava = "java"
)

var RequiredLanguages = []string{
	LanguageRust, LanguageTS, LanguageGo, LanguagePy, LanguageJava,
}

var ErrSkipped = errors.New("case toolchain unavailable")

type Plan struct {
	ID              string    `json:"id"`
	Lang            string    `json:"lang"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	TimeoutSeconds  int       `json:"timeout_seconds"`
	Commands        []Command `json:"commands,omitempty"`
	Variants        []Variant `json:"variants,omitempty"`
	Acceptance      []string  `json:"acceptance"`
	SourceFiles     []string  `json:"source_files"`
	ExcludedPaths   []string  `json:"excluded_paths,omitempty"`
	DeterminismNote string    `json:"determinism_note"`
}

type Variant struct {
	Name     string    `json:"name"`
	Probe    []string  `json:"probe,omitempty"`
	Commands []Command `json:"commands"`
}

type Command struct {
	Name     string            `json:"name"`
	Argv     []string          `json:"argv"`
	Optional bool              `json:"optional,omitempty"`
	Env      map[string]string `json:"env,omitempty"`
}

var identifierRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var slugRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func (p Plan) Timeout() time.Duration {
	return time.Duration(p.TimeoutSeconds) * time.Second
}

func (p Plan) variants() []Variant {
	if len(p.Variants) > 0 {
		return p.Variants
	}
	return []Variant{{Name: "default", Commands: p.Commands}}
}
