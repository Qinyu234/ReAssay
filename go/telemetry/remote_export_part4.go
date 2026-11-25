package telemetry

import (
	"context"
	"strings"
)

func (e *remoteExporter) Shutdown(context.Context) error {
	return nil
}
func (e *remoteExporter) fail(err error) {
	if e == nil || e.recorder == nil {
		return
	}
	e.recorder.recordRemoteError(err)
}
func remoteSnippet(raw []byte) string {
	message := strings.TrimSpace(string(raw))
	if message == "" {
		return "(no response body)"
	}
	runes := []rune(message)
	if len(runes) > maxRemoteErrorChars {
		return string(runes[:maxRemoteErrorChars]) + "…"
	}
	return message
}
