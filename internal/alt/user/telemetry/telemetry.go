package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"reassay/internal/alt/kernel/journal"
)

type Options struct {
	Root           string
	OTLPEndpoint   string
	OTLPHeaders    map[string]string
	ServiceName    string
	ServiceVersion string
}

type Span struct {
	TraceID           string            `json:"trace_id"`
	SpanID            string            `json:"span_id"`
	ParentSpanID      string            `json:"parent_span_id,omitempty"`
	Name              string            `json:"name"`
	Kind              string            `json:"kind"`
	StartTimeUnixNano int64             `json:"start_time_unix_nano"`
	EndTimeUnixNano   int64             `json:"end_time_unix_nano,omitempty"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	Status            string            `json:"status"`
	TraceFlags        string            `json:"trace_flags,omitempty"`
}

type Recorder struct {
	mu             sync.Mutex
	file           *os.File
	path           string
	serviceName    string
	serviceVersion string
	endpoint       string
	headers        map[string]string
	client         *http.Client
	queue          chan Span
	stop           chan struct{}
	done           chan struct{}
	closed         bool
}

type spanContextKey struct{}

func New(options Options) (*Recorder, error) {
	if strings.TrimSpace(options.Root) == "" {
		return nil, errors.New("telemetry: root is required")
	}
	directory, err := filepath.Abs(options.Root)
	if err != nil {
		return nil, errors.New("telemetry: invalid root")
	}
	if filepath.Base(directory) != ".reassay" {
		directory = filepath.Join(directory, ".reassay")
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, errors.New("telemetry: directory unavailable")
	}
	if err := journal.SecurePath(directory, true); err != nil {
		return nil, errors.New("telemetry: directory permissions failed")
	}
	path := filepath.Join(directory, "traces.jsonl")
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("telemetry: span file is not regular")
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("telemetry: span file unavailable")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, errors.New("telemetry: span file unavailable")
	}
	if err := journal.SecurePath(path, false); err != nil {
		_ = file.Close()
		return nil, errors.New("telemetry: span permissions failed")
	}
	serviceName := options.ServiceName
	if serviceName == "" {
		serviceName = "reassay"
	}
	serviceVersion := options.ServiceVersion
	if serviceVersion == "" {
		serviceVersion = "dev"
	}
	recorder := &Recorder{file: file, path: path, serviceName: serviceName, serviceVersion: serviceVersion, endpoint: strings.TrimSpace(options.OTLPEndpoint), headers: cloneHeaders(options.OTLPHeaders), client: &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: nil}}, queue: make(chan Span, 256), stop: make(chan struct{}), done: make(chan struct{})}
	if recorder.endpoint != "" {
		if err := validateOTLPEndpoint(recorder.endpoint); err != nil {
			_ = file.Close()
			return nil, err
		}
		go recorder.exportLoop()
	} else {
		close(recorder.done)
	}
	return recorder, nil
}

func Start(ctx context.Context, recorder *Recorder, name string) (context.Context, *Span) {
	traceID, parentSpanID, flags := contextIDs(ctx)
	spanID := randomHex(8)
	span := &Span{TraceID: traceID, SpanID: spanID, ParentSpanID: parentSpanID, Name: name, Kind: "server", StartTimeUnixNano: time.Now().UnixNano(), Status: "ok", TraceFlags: flags}
	if recorder != nil {
		span.Attributes = map[string]string{"service.name": recorder.serviceName}
	}
	return context.WithValue(ctx, spanContextKey{}, span), span
}

func End(ctx context.Context, recorder *Recorder, span *Span, status string) {
	if span == nil {
		return
	}
	span.EndTimeUnixNano = time.Now().UnixNano()
	if status == "" {
		status = "ok"
	}
	span.Status = status
	if recorder == nil {
		return
	}
	if err := recorder.write(span); err != nil {
		span.Status = "error"
		return
	}
	if recorder.endpoint != "" {
		select {
		case recorder.queue <- *span:
		default:
		}
	}
}

func (r *Recorder) write(span *Span) error {
	if span == nil || len(span.Name) > 512 {
		return errors.New("telemetry: invalid span")
	}
	data, err := json.Marshal(span)
	if err != nil || len(data) > 1<<20 {
		return errors.New("telemetry: invalid span encoding")
	}
	data = append(data, '\n')
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return errors.New("telemetry: recorder closed")
	}
	written, err := r.file.Write(data)
	if err != nil || written != len(data) {
		return errors.New("telemetry: span write failed")
	}
	return r.file.Sync()
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true
	r.mu.Unlock()
	close(r.stop)
	select {
	case <-r.done:
	case <-time.After(3 * time.Second):
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.file.Close(); err != nil {
		return errors.New("telemetry: recorder close failed")
	}
	return nil
}

func (r *Recorder) Path() string {
	return r.path
}

func (r *Recorder) exportLoop() {
	defer close(r.done)
	for {
		select {
		case span := <-r.queue:
			if err := r.export(span); err != nil {
				continue
			}
		case <-r.stop:
			for {
				select {
				case span := <-r.queue:
					_ = r.export(span)
				default:
					return
				}
			}
		}
	}
}

func (r *Recorder) export(span Span) error {
	payload := map[string]any{
		"resourceSpans": []any{map[string]any{
			"resource": map[string]any{"attributes": []any{map[string]any{"key": "service.name", "value": map[string]any{"stringValue": r.serviceName}}, map[string]any{"key": "service.version", "value": map[string]any{"stringValue": r.serviceVersion}}}},
			"scopeSpans": []any{map[string]any{"scope": map[string]any{"name": "reassay"}, "spans": []any{map[string]any{
				"traceId":           span.TraceID,
				"spanId":            span.SpanID,
				"parentSpanId":      span.ParentSpanID,
				"name":              span.Name,
				"kind":              2,
				"startTimeUnixNano": fmt.Sprintf("%d", span.StartTimeUnixNano),
				"endTimeUnixNano":   fmt.Sprintf("%d", span.EndTimeUnixNano),
				"attributes":        otlpAttributes(span.Attributes),
				"status":            map[string]any{"code": spanStatus(span.Status)},
			}}}},
		}},
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, r.endpoint, strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	r.mu.Lock()
	headers := cloneHeaders(r.headers)
	r.mu.Unlock()
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := r.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New("telemetry: export rejected")
	}
	return nil
}

func otlpAttributes(attributes map[string]string) []any {
	items := make([]any, 0, len(attributes))
	for key, value := range attributes {
		items = append(items, map[string]any{"key": key, "value": map[string]any{"stringValue": value}})
	}
	return items
}

func spanStatus(status string) int {
	if status == "error" {
		return 2
	}
	return 1
}

func validateOTLPEndpoint(endpoint string) error {
	if strings.TrimSpace(endpoint) != endpoint || strings.ContainsAny(endpoint, "\r\n") {
		return errors.New("telemetry: invalid OTLP endpoint")
	}
	request, err := http.NewRequest(http.MethodPost, endpoint, nil)
	if err != nil || request.URL.Host == "" || request.URL.User != nil {
		return errors.New("telemetry: invalid OTLP endpoint")
	}
	if request.URL.Scheme != "https" && !(request.URL.Scheme == "http" && loopbackHost(request.URL.Hostname())) {
		return errors.New("telemetry: OTLP endpoint must use HTTPS or loopback HTTP")
	}
	return nil
}

func loopbackHost(host string) bool {
	if strings.EqualFold(strings.TrimSuffix(host, "."), "localhost") {
		return true
	}
	host = strings.Trim(host, "[]")
	if index := strings.LastIndex(host, "%"); index >= 0 {
		host = host[:index]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func contextIDs(ctx context.Context) (string, string, string) {
	if ctx != nil {
		if span, ok := ctx.Value(spanContextKey{}).(*Span); ok && span != nil {
			return span.TraceID, span.SpanID, span.TraceFlags
		}
	}
	traceparent, _ := ctx.Value(traceparentContextKey{}).(string)
	traceID, parentSpanID, flags, err := ParseTraceparent(traceparent)
	if err == nil {
		return traceID, parentSpanID, flags
	}
	return randomHex(16), "", "01"
}

func Traceparent(ctx context.Context) string {
	span, _ := ctx.Value(spanContextKey{}).(*Span)
	if span == nil {
		return ""
	}
	return "00-" + span.TraceID + "-" + span.SpanID + "-" + span.TraceFlags
}

func SpanID(ctx context.Context) string {
	span, _ := ctx.Value(spanContextKey{}).(*Span)
	if span == nil {
		return ""
	}
	return span.SpanID
}

type traceparentContextKey struct{}

func WithTraceparent(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, traceparentContextKey{}, value)
}

func ParseTraceparent(value string) (string, string, string, error) {
	parts := strings.Split(strings.TrimSpace(value), "-")
	if len(parts) != 4 || len(parts[0]) != 2 || !validHex(parts[0]) || strings.EqualFold(parts[0], "ff") || len(parts[1]) != 32 || len(parts[2]) != 16 || len(parts[3]) != 2 {
		return "", "", "", errors.New("invalid traceparent")
	}
	if !validHex(parts[1]) || !validHex(parts[2]) || isZeroHex(parts[1]) || isZeroHex(parts[2]) || !validHex(parts[3]) {
		return "", "", "", errors.New("invalid traceparent")
	}
	return strings.ToLower(parts[1]), strings.ToLower(parts[2]), strings.ToLower(parts[3]), nil
}

func validHex(value string) bool {
	_, err := hex.DecodeString(value)
	return err == nil
}

func isZeroHex(value string) bool {
	return strings.Trim(value, "0") == ""
}

func randomHex(bytes int) string {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return strings.Repeat("0", bytes*2)
	}
	return hex.EncodeToString(value)
}

func cloneHeaders(headers map[string]string) map[string]string {
	if len(headers) == 0 {
		return nil
	}
	output := make(map[string]string, len(headers))
	for key, value := range headers {
		output[key] = value
	}
	return output
}
