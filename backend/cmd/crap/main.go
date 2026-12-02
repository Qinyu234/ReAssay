// Command crap computes the Change Risk Anti-Patterns score per function.
//
//	CRAP(m) = CC(m)^2 * (1 - coverage(m))^3 + CC(m)
//
// CC is cyclomatic complexity (v1, the same rule gocyclo uses) computed
// in-process over go/ast, so this tool needs no third-party dependency and works
// on an offline host. Coverage comes from `go test -coverprofile`, joined by
// function body line range.
//
// # Why a gate, not a report
//
// Complex, untested code is exactly where security bugs live. The policy is
// pinned in backend/README.md:
//
//	security-boundary packages   CRAP <= 8
//	everything else              CRAP <= 30
//
// Any function above its threshold fails the command with exit status 1, so CI
// cannot go green while the boundary code rots.
//
// # Usage
//
//	# one-shot: run tests, then analyse
//	go run ./cmd/crap -root . -security-pkgs internal/securepath,internal/hlc
//
//	# reuse an existing profile
//	go run ./cmd/crap -coverprofile coverage.out
//
//	# emit machine-readable output for a dashboard
//	go run ./cmd/crap -json crap.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "crap: %v\n", err)
		os.Exit(1)
	}
}

type config struct {
	root         string
	coverProfile string
	securityPkgs string
	onlyPkgs     string
	jsonOut      string
	threshold    float64
	defaultTh    float64
	noRun        bool
	quiet        bool
	exclude      string
}

func parseFlags() (*config, error) {
	c := &config{}
	flag.StringVar(&c.root, "root", ".", "module root to analyse (must contain go.mod)")
	flag.StringVar(&c.coverProfile, "coverprofile", "", "existing coverage profile; when empty, `go test` is run to produce one")
	flag.StringVar(&c.securityPkgs, "security-pkgs", "internal/securepath,internal/hlc",
		"comma-separated package path suffixes treated as security boundaries")
	flag.StringVar(&c.onlyPkgs, "only", "",
		"comma-separated package path suffixes to analyse; empty means the whole module")
	flag.StringVar(&c.jsonOut, "json", "", "write a JSON report to this path")
	flag.Float64Var(&c.threshold, "security-threshold", 8, "CRAP ceiling for security-boundary packages")
	flag.Float64Var(&c.defaultTh, "threshold", 30, "CRAP ceiling for all other packages")
	flag.BoolVar(&c.noRun, "no-run", false, "never run go test (require -coverprofile)")
	flag.BoolVar(&c.quiet, "quiet", false, "only print the summary and violations")
	flag.StringVar(&c.exclude, "exclude", "", "regexp of file paths to exclude from complexity analysis")
	flag.Parse()
	return c, nil
}

func run() error {
	c, err := parseFlags()
	if err != nil {
		return err
	}
	root, err := filepath.Abs(c.root)
	if err != nil {
		return err
	}

	module, err := ModulePath(root)
	if err != nil {
		return err
	}

	// -----------------------------------------------------------------------
	// Coverage
	// -----------------------------------------------------------------------
	profilePath := c.coverProfile
	if profilePath == "" {
		if c.noRun {
			return fmt.Errorf("-no-run requires -coverprofile")
		}
		profilePath, err = runTests(root)
		if err != nil {
			return err
		}
	}
	abs := profilePath
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(root, profilePath)
	}
	cov, err := LoadCoverage(abs)
	if err != nil {
		return fmt.Errorf("load coverage %s: %w", abs, err)
	}

	// -----------------------------------------------------------------------
	// Complexity
	// -----------------------------------------------------------------------
	var exclude *regexp.Regexp
	if c.exclude != "" {
		exclude, err = regexp.Compile(c.exclude)
		if err != nil {
			return fmt.Errorf("bad -exclude regexp: %w", err)
		}
	}
	funcs, err := AnalyzeDir(root, module, exclude)
	if err != nil {
		return err
	}
	if len(funcs) == 0 {
		return fmt.Errorf("no functions found under %s", root)
	}
	// Restrict the gate to the packages this run owns. Without this, a
	// concurrent change in an unrelated package fails a gate its author never
	// opted into, and the report drowns the signal in someone else's scores.
	if c.onlyPkgs != "" {
		funcs = filterPackages(funcs, module, splitList(c.onlyPkgs))
		if len(funcs) == 0 {
			return fmt.Errorf("no functions matched -only %q", c.onlyPkgs)
		}
	}

	security := splitList(c.securityPkgs)
	thresholdFor := func(pkg string) float64 {
		if packageMatches(pkg, module, security) {
			return c.threshold
		}
		return c.defaultTh
	}

	rows := BuildRows(funcs, cov, thresholdFor)

	// -----------------------------------------------------------------------
	// Report
	// -----------------------------------------------------------------------
	if !c.quiet {
		printTable(rows)
	}
	violations, noCov := summarise(c, rows)

	if c.jsonOut != "" {
		if err := writeJSON(c.jsonOut, module, c, rows, violations); err != nil {
			return err
		}
		fmt.Printf("\nJSON report written to %s\n", c.jsonOut)
	}

	// -----------------------------------------------------------------------
	// Gate
	// -----------------------------------------------------------------------
	fmt.Printf("\n%-38s %s\n", "CRAP gate", strings.Repeat("-", 30))
	fmt.Printf("  functions analysed : %d\n", len(rows))
	fmt.Printf("  security threshold : %.1f\n", c.threshold)
	fmt.Printf("  default threshold  : %.1f\n", c.defaultTh)
	fmt.Printf("  violations         : %d\n", len(violations))
	if noCov > 0 {
		fmt.Printf("  no coverage data   : %d (scored as 0%% covered)\n", noCov)
	}

	if len(violations) > 0 {
		fmt.Printf("\nViolations (function exceeds its package threshold):\n")
		for _, v := range violations {
			fmt.Printf("  %-40s CC=%2d cov=%5.1f%% CRAP=%6.2f > %.1f\n",
				v.Display(), v.CC, v.Coverage*100, v.CRAP, v.Threshold)
		}
		return fmt.Errorf("%d function(s) exceed the CRAP threshold", len(violations))
	}
	fmt.Printf("\nCRAP gate passed: no function exceeds its threshold.\n")
	return nil
}

// filterPackages keeps only the functions whose package matches one of the given
// path suffixes.
func filterPackages(funcs []Function, module string, suffixes []string) []Function {
	out := make([]Function, 0, len(funcs))
	for _, f := range funcs {
		if packageMatches(f.Package, module, suffixes) {
			out = append(out, f)
		}
	}
	return out
}

// packageMatches reports whether pkg equals or is a sub-package of one of the
// suffixes, matching on path-element boundaries so "internal/hlc" does not also
// match "internal/hlcx".
func packageMatches(pkg, module string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if pkg == suffix || pkg == module+"/"+suffix || strings.HasSuffix(pkg, "/"+suffix) {
			return true
		}
	}
	return false
}

// splitList trims and drops empties.
func splitList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// runTests executes `go test -coverprofile` across the module and returns the
// profile path.
func runTests(root string) (string, error) {
	out := filepath.Join(root, "coverage.out")
	cmd := exec.Command("go", "test",
		"-covermode=atomic",
		"-coverpkg=./...",
		"-coverprofile="+out,
		"./...")
	cmd.Dir = root
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("go test -coverprofile: %w", err)
	}
	return out, nil
}

// printTable renders the per-function report, highest CRAP first.
func printTable(rows []Row) {
	fmt.Printf("%-40s %-26s %3s %8s %6s %8s %s\n",
		"FUNCTION", "LOCATION", "CC", "COVERED", "COV%", "CRAP", "")
	fmt.Println(strings.Repeat("-", 110))
	for _, r := range rows {
		covCell := fmt.Sprintf("%d/%d", r.Covered, r.Total)
		pctCell := "   n/a"
		if r.HasCov {
			pctCell = fmt.Sprintf("%6.1f", r.Coverage*100)
		}
		flag := ""
		if r.OverBudget {
			flag = "  <-- OVER"
		}
		fmt.Printf("%-40s %-26s %3d %8s %6s %8.2f%s\n",
			truncate(r.Display(), 40),
			truncate(fmt.Sprintf("%s:%d", r.File, r.Line), 26),
			r.CC, covCell, pctCell, r.CRAP, flag)
	}
}

// summarise splits rows into violations and counts functions with no coverage
// data, printing the no-coverage list because it is a hole in the gate.
func summarise(c *config, rows []Row) (violations []Row, noCov int) {
	for _, r := range rows {
		if !r.HasCov {
			noCov++
			if !c.quiet {
				fmt.Printf("\nno coverage blocks for %s (%s:%d) -- scored as 0%%\n",
					r.Display(), r.File, r.Line)
			}
		}
		if r.OverBudget {
			violations = append(violations, r)
		}
	}
	sort.SliceStable(violations, func(i, j int) bool { return violations[i].CRAP > violations[j].CRAP })
	return violations, noCov
}

// truncate shortens s to n runes with an ellipsis.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n <= 1 {
		return s[:n]
	}
	return s[:n-1] + "~"
}

// jsonReport is the machine-readable form.
type jsonReport struct {
	Module     string  `json:"module"`
	Security   float64 `json:"security_threshold"`
	Default    float64 `json:"default_threshold"`
	Functions  int     `json:"functions"`
	Violations int     `json:"violations"`
	Rows       []Row   `json:"rows"`
}

func writeJSON(path, module string, c *config, rows []Row, violations []Row) error {
	rep := jsonReport{
		Module:     module,
		Security:   c.threshold,
		Default:    c.defaultTh,
		Functions:  len(rows),
		Violations: len(violations),
		Rows:       rows,
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
