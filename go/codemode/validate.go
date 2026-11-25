package codemode

import (
	"errors"
	"strings"

	"reassay/bash"
)

var errNoCommands = errors.New("codemode: source has no commands")

func validateAtom(atom bash.Atom) error {
	if len(atom.External) == 0 {
		return nil
	}
	return validateProgram(atom.External[0])
}

func validateProgram(program string) error {
	normalized := strings.ToLower(strings.ReplaceAll(program, `\`, "/"))
	if strings.HasPrefix(normalized, "./") || strings.HasPrefix(normalized, "../") {
		return errors.New("codemode: local executable paths are not allowed")
	}
	return nil
}
