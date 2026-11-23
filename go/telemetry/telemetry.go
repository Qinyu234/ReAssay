package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const (
	tracesDirName = "traces"
	tracerName    = "reassay"
	closeTimeout  = 3 * time.Second
)

type Recorder struct {
	path     string
	mu       sync.Mutex
	file     *os.File
	provider *sdktrace.TracerProvider
	tracer   trace.Tracer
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

func Open(stateDir string) (*Recorder, error) {
	if stateDir == "" {
		return nil, errors.New("telemetry: 状态目录不能为空")
	}
	dir := filepath.Join(stateDir, tracesDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("telemetry: 创建轨迹目录 %s: %w", dir, err)
	}
	name := fmt.Sprintf("%d-%d.jsonl", os.Getpid(), time.Now().UnixNano())
	path := filepath.Join(dir, name)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("telemetry: 打开轨迹文件 %s: %w", path, err)
	}
	recorder := &Recorder{path: path, file: file}
	exporter := &spanExporter{recorder: recorder}
	recorder.provider = sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sdktrace.NewSimpleSpanProcessor(exporter)),
	)
	recorder.tracer = recorder.provider.Tracer(tracerName)
	return recorder, nil
}

func (r *Recorder) Close() error {
	if r == nil || r.provider == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
	defer cancel()
	shutdownErr := r.provider.Shutdown(ctx)
	r.mu.Lock()
	file := r.file
	r.file = nil
	r.mu.Unlock()
	var closeErr error
	if file != nil {
		closeErr = file.Close()
	}
	if shutdownErr != nil {
		return fmt.Errorf("telemetry: 关闭记录器: %w", shutdownErr)
	}
	if closeErr != nil {
		return fmt.Errorf("telemetry: 关闭轨迹文件: %w", closeErr)
	}
	return nil
}

func (r *Recorder) Path() string {
	if r == nil {
		return ""
	}
	return r.path
}

func (r *Recorder) Start(ctx context.Context, name string, kind trace.SpanKind, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	if ctx == nil {
		ctx = context.Background()
	}
	recorder := r
	if recorder == nil {
		recorder = noopRecorder
	}
	ctx = context.WithValue(ctx, recorderKey{}, recorder)
	tracer := recorder.tracer
	if tracer == nil {
		tracer = noopRecorder.tracer
	}
	return tracer.Start(ctx, name, trace.WithSpanKind(kind), trace.WithAttributes(attrs...))
}

func (r *Recorder) Middleware(component string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx := traceContextPropagator.Extract(req.Context(), propagation.HeaderCarrier(req.Header))
		ctx, span := r.Start(ctx, component+".http", trace.SpanKindServer,
			attribute.String("http.request.method", req.Method),
			attribute.String("url.path", req.URL.Path),
			attribute.String("reassay.component", component),
		)
		defer span.End()
		sc := span.SpanContext()
		if sc.IsValid() {
			w.Header().Set("traceparent", formatTraceparent(sc))
			if state := sc.TraceState().String(); state != "" {
				w.Header().Set("tracestate", state)
			}
		}
		next.ServeHTTP(w, req.WithContext(ctx))
	})
}

func (r *Recorder) Inject(ctx context.Context, header http.Header) {
	if header == nil || ctx == nil {
		return
	}
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return
	}
	traceContextPropagator.Inject(ctx, propagation.HeaderCarrier(header))
}

func From(ctx context.Context) *Recorder {
	if ctx != nil {
		if recorder, ok := ctx.Value(recorderKey{}).(*Recorder); ok && recorder != nil {
			return recorder
		}
	}
	return noopRecorder
}

func TraceIDs(ctx context.Context) (traceID, spanID string) {
	if ctx == nil {
		return "", ""
	}
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return "", ""
	}
	return sc.TraceID().String(), sc.SpanID().String()
}

func StatusCode(code codes.Code) string {
	switch code {
	case codes.Ok:
		return "STATUS_CODE_OK"
	case codes.Error:
		return "STATUS_CODE_ERROR"
	default:
		return "STATUS_CODE_UNSET"
	}
}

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
		return fmt.Errorf("telemetry: 写入轨迹: %w", err)
	}
	if err := r.file.Sync(); err != nil {
		return fmt.Errorf("telemetry: 同步轨迹: %w", err)
	}
	return nil
}

func encodeSpan(span sdktrace.ReadOnlySpan) ([]byte, error) {
	sc := span.SpanContext()
	record := spanRecord{
		TraceID:           sc.TraceID().String(),
		SpanID:            sc.SpanID().String(),
		Name:              span.Name(),
		Kind:              spanKindText(span.SpanKind()),
		StartTimeUnixNano: strconv.FormatInt(span.StartTime().UnixNano(), 10),
		EndTimeUnixNano:   strconv.FormatInt(span.EndTime().UnixNano(), 10),
		Attributes:        attributeMap(span.Attributes()),
		Status:            spanStatus{Code: StatusCode(span.Status().Code)},
		Events:            eventRecords(span.Events()),
	}
	if parent := span.Parent(); parent.IsValid() {
		record.ParentSpanID = parent.SpanID().String()
	}
	line, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("telemetry: 编码轨迹: %w", err)
	}
	return append(line, '\n'), nil
}

func attributeMap(attrs []attribute.KeyValue) map[string]string {
	if len(attrs) == 0 {
		return nil
	}
	out := make(map[string]string, len(attrs))
	for _, attr := range attrs {
		out[string(attr.Key)] = attributeText(attr.Value)
	}
	return out
}

func attributeText(value attribute.Value) string {
	switch value.Type() {
	case attribute.STRING:
		return value.AsString()
	case attribute.INT64:
		return strconv.FormatInt(value.AsInt64(), 10)
	case attribute.FLOAT64:
		return strconv.FormatFloat(value.AsFloat64(), 'g', -1, 64)
	case attribute.BOOL:
		return strconv.FormatBool(value.AsBool())
	case attribute.STRINGSLICE:
		return strings.Join(value.AsStringSlice(), ",")
	default:
		return fmt.Sprint(value.AsInterface())
	}
}

func eventRecords(events []sdktrace.Event) []spanEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]spanEvent, 0, len(events))
	for _, event := range events {
		out = append(out, spanEvent{
			Name:         event.Name,
			TimeUnixNano: strconv.FormatInt(event.Time.UnixNano(), 10),
		})
	}
	return out
}

func spanKindText(kind trace.SpanKind) string {
	switch kind {
	case trace.SpanKindServer:
		return "SPAN_KIND_SERVER"
	case trace.SpanKindClient:
		return "SPAN_KIND_CLIENT"
	case trace.SpanKindProducer:
		return "SPAN_KIND_PRODUCER"
	case trace.SpanKindConsumer:
		return "SPAN_KIND_CONSUMER"
	case trace.SpanKindInternal:
		return "SPAN_KIND_INTERNAL"
	default:
		return "SPAN_KIND_UNSPECIFIED"
	}
}

func formatTraceparent(sc trace.SpanContext) string {
	flags := "00"
	if sc.IsSampled() {
		flags = "01"
	}
	return fmt.Sprintf("00-%s-%s-%s", sc.TraceID().String(), sc.SpanID().String(), flags)
}
