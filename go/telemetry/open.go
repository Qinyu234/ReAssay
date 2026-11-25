package telemetry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func Open(stateDir string) (*Recorder, error) {
	if stateDir == "" {
		return nil, errors.New("telemetry: the state directory must not be empty")
	}
	dir := filepath.Join(stateDir, tracesDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("telemetry: create trace directory %s: %w", dir, err)
	}
	name := fmt.Sprintf("%d-%d.jsonl", os.Getpid(), time.Now().UnixNano())
	path := filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("telemetry: open trace file %s: %w", path, err)
	}
	cfg := resolveOTLPConfig(os.Getenv)
	recorder := &Recorder{
		path: path, file: file, remoteEndpoint: cfg.endpoint, remoteDisabled: cfg.disabled,
	}
	exporter := &spanExporter{recorder: recorder}
	options := []sdktrace.TracerProviderOption{
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sdktrace.NewSimpleSpanProcessor(exporter)),
	}
	if cfg.endpoint != "" {
		recorder.remote = newRemoteExporter(recorder, cfg)
		options = append(options, sdktrace.WithSpanProcessor(sdktrace.NewBatchSpanProcessor(
			recorder.remote, sdktrace.WithMaxQueueSize(512), sdktrace.WithMaxExportBatchSize(128),
			sdktrace.WithBatchTimeout(2*time.Second), sdktrace.WithExportTimeout(remoteTimeout),
		)))
	}
	recorder.provider = sdktrace.NewTracerProvider(options...)
	recorder.tracer = recorder.provider.Tracer(tracerName)
	return recorder, nil
}
