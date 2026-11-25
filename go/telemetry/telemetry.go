package telemetry

import (
	"os"
	"sync"
	"time"

	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const (
	tracesDirName = "traces"
	tracerName    = "reassay"
	closeTimeout  = 5 * time.Second
)

type Recorder struct {
	path           string
	mu             sync.Mutex
	file           *os.File
	provider       *sdktrace.TracerProvider
	tracer         trace.Tracer
	remote         *remoteExporter
	remoteEndpoint string
	remoteDisabled string
	errMu          sync.Mutex
	lastError      string
}

type recorderKey struct{}

var noopRecorder = &Recorder{tracer: trace.NewNoopTracerProvider().Tracer(tracerName)}

var traceContextPropagator = propagation.TraceContext{}

type spanRecord struct {
	TraceID           string            `json:"traceId"`
	SpanID            string            `json:"spanId"`
	ParentSpanID      string            `json:"parentSpanId,omitempty"`
	Name              string            `json:"name"`
	Kind              string            `json:"kind"`
	StartTimeUnixNano string            `json:"startTimeUnixNano"`
	EndTimeUnixNano   string            `json:"endTimeUnixNano"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	Status            spanStatus        `json:"status"`
	Events            []spanEvent       `json:"events,omitempty"`
}

type spanStatus struct {
	Code string `json:"code"`
}

type spanEvent struct {
	Name         string `json:"name"`
	TimeUnixNano string `json:"timeUnixNano"`
}

type spanExporter struct {
	recorder *Recorder
}
