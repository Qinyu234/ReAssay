package securepath

import (
	"strings"
	"testing"
)

func TestTeethShapeRulesInjectDefectsAndExpectFailure(t *testing.T) {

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

func mutationIsVisibleComponent(t *testing.T, broken func(string, Options) bool) bool {
	t.Helper()
	opts := Options{MaxComponent: MaxComponentLen}
	for _, tc := range attackCorpus {
		if strings.ContainsAny(tc.Input, `/\`) || tc.Input == "" {

			continue
		}
		real := ValidateComponentOpts(tc.Input, opts) == nil
		if real != broken(tc.Input, opts) {
			return true
		}
	}
	return false
}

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
					return true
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

func mutationIsVisibleRelative(t *testing.T, broken func(string, Options) bool) bool {
	t.Helper()
	opts := Options{MaxPath: MaxPathLen, MaxComponent: MaxComponentLen}
	for _, tc := range allCorpusCases() {
		if len(tc.Input) > MaxPathLen {
			continue
		}
		real := ValidateRelativeOpts(tc.Input, opts) == nil
		if real != broken(tc.Input, opts) {
			return true
		}
	}
	return false
}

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
