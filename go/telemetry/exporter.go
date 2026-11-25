package telemetry

import (
	"context"
	"fmt"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func (e *spanExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	for _, span := range spans {
		line, err := encodeSpan(span)
		if err != nil {
			return err
		}
		if err := e.recorder.writeLine(line); err != nil {
			return err
		}
	}
	return nil
}

func (e *spanExporter) Shutdown(context.Context) error {
	return nil
}

func (r *Recorder) writeLine(line []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	if _, err := r.file.Write(line); err != nil {
		return fmt.Errorf("telemetry: write trace: %w", err)
	}
	if err := r.file.Sync(); err != nil {
		return fmt.Errorf("telemetry: sync trace: %w", err)
	}
	return nil
}
