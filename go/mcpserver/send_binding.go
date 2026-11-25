package mcpserver

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"

	"reassay/executor"
	"reassay/modelserver"
	"reassay/store"
)

func storeOperation(op executor.Operation) *store.Operation {
	return &store.Operation{
		ID: op.ID, Kind: op.Kind, Tool: op.Tool, Path: op.Path, Command: op.Command,
		Reversibility: op.Reversibility, Writes: op.Writes, NeedsCheckpoint: op.NeedsCheckpoint,
		Residuals: op.Residuals, Reason: op.Reason, Denied: op.Denied,
		TraceID: op.TraceID, SpanID: op.SpanID,
	}
}

func digestContext(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func configurationID(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.ID
}

func configurationRevision(bound *boundConfiguration) int64 {
	if bound == nil {
		return 0
	}
	return bound.Revision.Revision
}

func configurationDigest(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.Digest
}

func boundPersonaID(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.PersonaID
}

func boundPersonaRevision(bound *boundConfiguration) int64 {
	if bound == nil {
		return 0
	}
	return bound.PersonaRevision
}

func boundPersonaDigest(bound *boundConfiguration) string {
	if bound == nil {
		return ""
	}
	return bound.PersonaDigest
}

func toolNames(tools []modelserver.Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return names
}

func configurationBinding(bound *boundConfiguration, tools []string) *sendConfigurationBinding {
	if bound == nil {
		return nil
	}
	return &sendConfigurationBinding{
		ID: bound.ID, Revision: bound.Revision.Revision, Digest: bound.Digest,
		PersonaID: bound.PersonaID, PersonaRevision: bound.PersonaRevision,
		PersonaDigest: bound.PersonaDigest, Tools: tools,
	}
}
