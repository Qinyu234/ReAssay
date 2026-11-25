package codemode

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

func buildProgram(userID, source string, stages []Stage) (*Program, error) {
	digest, err := digestProgram(userID, source, stages)
	if err != nil {
		return nil, err
	}
	return &Program{userID: userID, source: source, digest: digest, stages: stages}, nil
}

func digestProgram(userID, source string, stages []Stage) (string, error) {
	payload := struct {
		UserID string  `json:"user_id"`
		Source string  `json:"source"`
		Stages []Stage `json:"stages"`
	}{UserID: userID, Source: source, Stages: stages}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("codemode: digest: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
