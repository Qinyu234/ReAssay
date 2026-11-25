package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func CheckFixtureFiles(dir string, plan Plan) error {
	seen := make(map[string]bool)
	hasTest := false
	for _, name := range plan.SourceFiles {
		if seen[name] {
			return fmt.Errorf("%s: duplicate source file %q", plan.ID, name)
		}
		seen[name] = true
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return fmt.Errorf("%s: source file %q: %w", plan.ID, name, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: source path %q is not a regular file", plan.ID, name)
		}
		base := strings.ToLower(filepath.Base(name))
		if isTestCase(name, base) {
			hasTest = true
		}
	}
	if !hasTest {
		return fmt.Errorf("%s: source_files must include a test file", plan.ID)
	}
	for _, name := range plan.ExcludedPaths {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name))); err == nil {
			return fmt.Errorf("%s: excluded path %q exists", plan.ID, name)
		}
	}
	return checkObsoletePlans(dir, plan.ID)
}

func isTestCase(name, base string) bool {
	if strings.Contains(base, "test") || strings.Contains(base, "spec") {
		return true
	}
	return hasTestDirectory(name)
}

func hasTestDirectory(name string) bool {
	for _, part := range strings.Split(filepath.ToSlash(name), "/") {
		if isTestSegment(part) {
			return true
		}
	}
	return false
}

func isTestSegment(part string) bool {
	return part == "test" || part == "tests" || part == "spec" || part == "specs"
}

func checkObsoletePlans(dir, id string) error {
	var found bool
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && path != dir && excludedDirectory(entry.Name()) {
			return filepath.SkipDir
		}
		found = found || (!entry.IsDir() && entry.Name() == "plan.json")
		return nil
	})
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("%s: obsolete plan.json fixture found", id)
	}
	return nil
}
