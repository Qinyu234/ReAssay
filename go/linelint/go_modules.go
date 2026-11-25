package linelint

import (
	"os"
	pathpkg "path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var modulePattern = regexp.MustCompile(`(?m)^module[ \t]+([^ \t\r\n]+)`)

type moduleInfo struct {
	root string
	path string
}

func loadModules(root string, paths []string) ([]moduleInfo, error) {
	modules := make([]moduleInfo, 0)
	for _, path := range paths {
		module, err := readModule(root, path)
		if err != nil {
			return nil, err
		}
		modules = append(modules, module)
	}
	sort.Slice(modules, func(i, j int) bool {
		return len(modules[i].root) > len(modules[j].root)
	})
	return modules, nil
}

func readModule(root, path string) (moduleInfo, error) {
	if filepath.Base(path) != "go.mod" {
		return moduleInfo{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return moduleInfo{}, err
	}
	return moduleInfo{root: moduleRoot(root, path), path: modulePath(data)}, nil
}

func moduleRoot(root, path string) string {
	relative, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil {
		return ""
	}
	return filepath.ToSlash(relative)
}

func modulePath(data []byte) string {
	match := modulePattern.FindSubmatch(data)
	if len(match) != 2 {
		return ""
	}
	value := string(match[1])
	unquoted, err := strconv.Unquote(value)
	if err == nil {
		return unquoted
	}
	return value
}

func packageImportPath(directory string, modules []moduleInfo) string {
	for _, module := range modules {
		if candidate, ok := moduleCandidate(directory, module); ok {
			return candidate
		}
	}
	return directory
}

func moduleCandidate(directory string, module moduleInfo) (string, bool) {
	if module.path == "" {
		return "", false
	}
	relative, ok := moduleRelative(directory, module.root)
	if !ok {
		return "", false
	}
	return moduleImportPath(module.path, relative), true
}

func moduleRelative(directory, root string) (string, bool) {
	if root == "." {
		return directory, true
	}
	if directory == root {
		return "", true
	}
	return strings.CutPrefix(directory, root+"/")
}

func moduleImportPath(module, relative string) string {
	if relative == "" {
		return module
	}
	return pathpkg.Join(module, relative)
}
