package codemode

import (
	"errors"
	"fmt"
	"strings"

	"reassay/bash"
)

func Compile(userID, source string) (*Program, error) {
	userID, err := validatePrincipal(userID)
	if err != nil {
		return nil, err
	}
	return compileSource(userID, source)
}

func validatePrincipal(userID string) (string, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return "", errors.New("codemode: user_id is required")
	}
	return userID, nil
}

func compileSource(userID, source string) (*Program, error) {
	script, err := bash.ParseScript(source)
	if err != nil {
		return nil, fmt.Errorf("codemode: compile: %w", err)
	}
	stages, err := compileStages(userID, script)
	if err != nil {
		return nil, err
	}
	return buildProgram(userID, source, stages)
}
