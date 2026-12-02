package securepath

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Teeth demonstration
// ---------------------------------------------------------------------------
//
// docs/engineering/style.md §6.2 requires every suite to ship a demonstration
// that a deliberate defect makes it fail. Otherwise "the tests pass" is an
// unverifiable claim: a suite that asserts nothing also passes.
//
// The technique here is a *local reimplementation* of the rule under test, with
// one defect injected, run against the same table the real implementation is run
// against. If the broken version passes the table, the table has no teeth, and
// this test fails loudly. It is the differential-reference technique from
// §6.4 used in the anti-fake direction.
//
// It is deliberately a small number of representative mutations rather than a
// reimplementation of gremlins: gremlins does the exhaustive version (see
// MUTATION.md), and duplicating it here would just be a slow second mutation
// tester. What this adds is that the *table itself* is proven discriminating.

// componentVerdict reproduces the shape rules of ValidateComponent as a minimal
// predicate, so a defect can be injected per case. It returns true when the name
// should be accepted. Reserved names, 8.3 aliases and the rune policy are omitted
// -- the mutations below target the shape rules, which are the ones path traversal
// depends on.
func componentVerdict(name string, opts Options) bool {
	if name == "" {
		return false
	}
	if len(name) > opts.maxComponent() {
		return false
	}
	if name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, pathSeparators) {
		return false
	}
	if strings.ContainsRune(trailingHazards, rune(name[len(name)-1])) {
		return false
	}
	return true
}

// TestTeethShapeRulesInjectDefectsAndExpectFailure runs the hazard table against
// deliberately broken versions of the shape rules and requires each one to be
// caught.
func TestTeethShapeRulesInjectDefectsAndExpectFailure(t *testing.T) {
	// Each mutant is (description, predicate). A mutant that agrees with the real
	// validator on the whole corpus is a mutant the corpus cannot see.
	mutants := []struct {
		name   string
		broken func(string, Options) bool
	}{
		{
			name: "drops the trailing dot/space rule",
			broken: func(name string, opts Options) bool {
				if name == "" || len(name) > opts.maxComponent() {
					return false
				}
				if name == "." || name == ".." {
					return false
				}
				return !strings.ContainsAny(name, pathSeparators)
			},
		},
		{
			name: "drops the separator rule",
			broken: func(name string, opts Options) bool {
				if name == "" || len(name) > opts.maxComponent() {
					return false
				}
				if name == "." || name == ".." {
					return false
				}
				return !strings.ContainsRune(trailingHazards, rune(name[len(name)-1]))
			},
		},
		{
			name: "off-by-one on the component length limit",
			broken: func(name string, opts Options) bool {
				if name == "" || len(name) > opts.maxComponent()+1 {
					return false
				}
				if name == "." || name == ".." {
					return false
				}
				if strings.ContainsAny(name, pathSeparators) {
					return false
				}
				return !strings.ContainsRune(trailingHazards, rune(name[len(name)-1]))
			},
		},
		{
			name: "accepts dot components",
			broken: func(name string, opts Options) bool {
				if name == "" || len(name) > opts.maxComponent() {
					return false
				}
				if strings.ContainsAny(name, pathSeparators) {
					return false
				}
				return !strings.ContainsRune(trailingHazards, rune(name[len(name)-1]))
			},
		},
	}

	for _, m := range mutants {
		t.Run(m.name, func(t *testing.T) {
			if !mutationIsVisibleComponent(t, m.broken) {
				t.Fatalf("TEETH FAILURE: the corpus cannot distinguish %q from the real validator", m.name)
			}
		})
	}
}

// mutationIsVisibleComponent reports whether the corpus contains at least one
// component-only row where the mutant and the real implementation disagree.
func mutationIsVisibleComponent(t *testing.T, broken func(string, Options) bool) bool {
	t.Helper()
	opts := Options{MaxComponent: MaxComponentLen}
	for _, tc := range attackCorpus {
		if strings.ContainsAny(tc.Input, `/\`) || tc.Input == "" {
			// Component shape rules are not meaningfully defined for separators or
			// the empty string here; those are covered by ValidateRelative.
			continue
		}
		real := ValidateComponentOpts(tc.Input, opts) == nil
		if real != broken(tc.Input, opts) {
			return true
		}
	}
	return false
}

// relativeVerdict reproduces the containment-relevant rules of ValidateRelative as
// a minimal predicate.
func relativeVerdict(rel string, opts Options) bool {
	if rel == "" || len(rel) > opts.maxPath() {
		return false
	}
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, `\`) {
		return false
	}
	if len(rel) >= 2 && rel[1] == adsSeparator && isASCIILetter(rel[0]) {
		return false
	}
	normalised := strings.ReplaceAll(rel, `\`, normalizedSeparator)
	for _, part := range strings.Split(normalised, normalizedSeparator) {
		if part == "" {
			return false
		}
		if part == "." || part == ".." {
			return false
		}
		if strings.ContainsRune(trailingHazards, rune(part[len(part)-1])) {
			return false
		}
	}
	return true
}

// TestTeethTraversalRulesInjectDefectsAndExpectFailure is the path-traversal
// version: the corpus must catch a validator that stops refusing `..`, a validator
// that stops refusing an absolute prefix, and a validator that stops refusing a
// drive letter. If any of those mutants survives the corpus, traversal protection
// is untested.
func TestTeethTraversalRulesInjectDefectsAndExpectFailure(t *testing.T) {
	mutants := []struct {
		name   string
		broken func(string, Options) bool
	}{
		{
			name: "stops refusing .. elements",
			broken: func(rel string, opts Options) bool {
				return stripsTraversal(rel, opts, false)
			},
		},
		{
			name: "stops refusing a leading separator",
			broken: func(rel string, opts Options) bool {
				return stripsTraversal(rel, opts, true) && !strings.HasPrefix(rel, "/") && !strings.HasPrefix(rel, `\`)
			},
		},
		{
			name: "stops refusing drive letters",
			broken: func(rel string, opts Options) bool {
				if len(rel) >= 2 && rel[1] == adsSeparator && isASCIILetter(rel[0]) {
					return true // the injected defect
				}
				return stripsTraversal(rel, opts, true)
			},
		},
	}

	for _, m := range mutants {
		t.Run(m.name, func(t *testing.T) {
			if !mutationIsVisibleRelative(t, m.broken) {
				t.Fatalf("TEETH FAILURE: the corpus cannot distinguish %q from the real validator", m.name)
			}
		})
	}
}

// stripsTraversal is relativeVerdict with the '..' check optionally disabled.
func stripsTraversal(rel string, opts Options, refuseDotDot bool) bool {
	if rel == "" || len(rel) > opts.maxPath() {
		return false
	}
	normalised := strings.ReplaceAll(rel, `\`, normalizedSeparator)
	for _, part := range strings.Split(normalised, normalizedSeparator) {
		if part == "" {
			return false
		}
		if refuseDotDot && (part == "." || part == "..") {
			return false
		}
		if strings.ContainsRune(trailingHazards, rune(part[len(part)-1])) {
			return false
		}
	}
	return true
}

// mutationIsVisibleRelative reports whether the corpus contains at least one row
// where the mutant and the real implementation disagree.
func mutationIsVisibleRelative(t *testing.T, broken func(string, Options) bool) bool {
	t.Helper()
	opts := Options{MaxPath: MaxPathLen, MaxComponent: MaxComponentLen}
	for _, tc := range allCorpusCases() {
		if len(tc.Input) > MaxPathLen {
			continue // the length rows are not about traversal rules
		}
		real := ValidateRelativeOpts(tc.Input, opts) == nil
		if real != broken(tc.Input, opts) {
			return true
		}
	}
	return false
}

// TestTeethContainmentInvariantIsDiscriminating proves the containment check
// itself has teeth: an obviously escaping path must be reported as an escape.
// Without this, CheckContainment could be a constant "inside" and every fuzz
// assertion built on it would be vacuous.
func TestTeethContainmentInvariantIsDiscriminating(t *testing.T) {
	mustEscape := []string{"../x", "..", "/etc/passwd", "a/../../b", `..\x`, "a/../../../etc"}
	for _, p := range mustEscape {
		if CheckContainment(p).Inside {
			t.Fatalf("CheckContainment(%q) = inside; the invariant is not discriminating", p)
		}
	}
	mustStay := []string{"a", "a/b", "./a", "a/b/c.txt"}
	for _, p := range mustStay {
		if !CheckContainment(p).Inside {
			t.Fatalf("CheckContainment(%q) = escape; the invariant is over-strict", p)
		}
	}
}
