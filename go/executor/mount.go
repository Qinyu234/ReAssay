package executor

import (
	"fmt"
	"os/user"
	"path/filepath"
	"strings"

	"reassay/bash"
)

func resolveMount(owner, project, root string) (bash.Mount, error) {
	if owner == "" {
		owner = defaultOwner()
	}
	if project == "" {
		absolute, err := filepath.Abs(root)
		if err != nil {
			absolute = filepath.Clean(root)
		}
		project = filepath.Base(absolute)
	}
	if !validMountName(owner) {
		return bash.Mount{}, fmt.Errorf("-owner %q is invalid: only letters, digits, - and _ are allowed; it must not be empty, . or ..", owner)
	}
	if !validMountName(project) {
		return bash.Mount{}, fmt.Errorf("-project %q is invalid: only letters, digits, - and _ are allowed; it must not be empty, . or ..", project)
	}
	return bash.Mount{Owner: owner, Project: project}, nil
}

func defaultOwner() string {
	if current, err := user.Current(); err == nil {
		name := current.Username
		if index := strings.LastIndexAny(name, `\/`); index >= 0 {
			name = name[index+1:]
		}
		if validMountName(name) {
			return name
		}
	}
	return "me"
}

func validMountName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}
