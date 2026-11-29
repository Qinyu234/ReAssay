package tape

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type requestHashInput struct {
	SessionID             string `json:"session_id"`
	Content               string `json:"content"`
	ConfigurationID       string `json:"configuration_id"`
	ConfigurationRevision int    `json:"configuration_revision"`
	WorkspaceID           string `json:"workspace_id"`
}

func hashKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func hashRequest(sessionID, content, configurationID string, revision int, workspaceID string) (string, error) {
	input := requestHashInput{
		SessionID:             sessionID,
		Content:               content,
		ConfigurationID:       configurationID,
		ConfigurationRevision: revision,
		WorkspaceID:           workspaceID,
	}
	data, err := json.Marshal(input)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
