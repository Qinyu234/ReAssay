package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func newRemoteExporter(recorder *Recorder, cfg otlpConfig) *remoteExporter {
	headers := make(http.Header)
	if cfg.headers != nil {
		headers = cfg.headers.Clone()
	}
	return &remoteExporter{
		recorder: recorder, endpoint: cfg.endpoint, headers: headers,
		client: &http.Client{Timeout: remoteTimeout},
	}
}

func (e *remoteExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	if e == nil || len(spans) == 0 {
		return nil
	}
	body, err := json.Marshal(buildOTLPPayload(spans))
	if err != nil {
		e.fail(fmt.Errorf("telemetry: encode OTLP payload: %w", err))
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), remoteTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(body))
	if err != nil {
		e.fail(fmt.Errorf("telemetry: build OTLP request: %w", err))
		return err
	}
	for key, values := range e.headers {
		for _, value := range values {
			request.Header.Add(key, value)
		}
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := e.client.Do(request)
	if err != nil {
		e.fail(fmt.Errorf("telemetry: OTLP export failed: %w", err))
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(response.Body, maxRemoteErrorBody))
		err := fmt.Errorf("telemetry: OTLP export returned %s: %s", response.Status, remoteSnippet(raw))
		e.fail(err)
		return err
	}
	return nil
}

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
