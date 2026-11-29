package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type TraceContext struct {
	TraceID string `json:"trace_id"`
	SpanID  string `json:"span_id"`
	Flags   byte   `json:"flags"`
}

func (t TraceContext) Valid() bool {
	return validHex(t.TraceID, 32) && validHex(t.SpanID, 16)
}

func (t TraceContext) Traceparent() string {
	if !t.Valid() {
		return ""
	}
	flag := "00"
	if t.Flags&1 != 0 {
		flag = "01"
	}
	return "00-" + t.TraceID + "-" + t.SpanID + "-" + flag
}

func ParseTraceparent(header string) (TraceContext, error) {
	parts := strings.Split(strings.TrimSpace(header), "-")
	if len(parts) != 4 || parts[0] != "00" {
		return TraceContext{}, errors.New("telemetry: invalid traceparent version")
	}
	if !validHex(parts[1], 32) || !validHex(parts[2], 16) || len(parts[3]) != 2 || !validHex(parts[3], 2) {
		return TraceContext{}, errors.New("telemetry: invalid traceparent fields")
	}
	flags, err := hex.DecodeString(parts[3])
	if err != nil {
		return TraceContext{}, errors.New("telemetry: invalid traceparent flags")
	}
	if parts[1] == strings.Repeat("0", 32) || parts[2] == strings.Repeat("0", 16) {
		return TraceContext{}, errors.New("telemetry: zero traceparent identifiers")
	}
	return TraceContext{TraceID: strings.ToLower(parts[1]), SpanID: strings.ToLower(parts[2]), Flags: flags[0]}, nil
}

func NewTraceContext() (TraceContext, error) {
	var ids [24]byte
	if _, err := rand.Read(ids[:]); err != nil {
		return TraceContext{}, fmt.Errorf("telemetry: generate trace context: %w", err)
	}
	return TraceContext{
		TraceID: hex.EncodeToString(ids[:16]),
		SpanID:  hex.EncodeToString(ids[16:24]),
		Flags:   1,
	}, nil
}

func validHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func Extract(header http.Header) (TraceContext, bool) {
	raw := header.Get("traceparent")
	if raw == "" {
		return TraceContext{}, false
	}
	context, err := ParseTraceparent(raw)
	if err != nil {
		return TraceContext{}, false
	}
	return context, true
}

func Inject(header http.Header, context TraceContext) {
	if !context.Valid() {
		return
	}
	header.Set("traceparent", context.Traceparent())
	header.Set("tracestate", "")
}

type Span struct {
	TraceID    string            `json:"trace_id"`
	SpanID     string            `json:"span_id"`
	ParentID   string            `json:"parent_id,omitempty"`
	Name       string            `json:"name"`
	Start      time.Time         `json:"start"`
	End        time.Time         `json:"end"`
	StatusCode string            `json:"status_code,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

func NewSpan(context TraceContext, name string) Span {
	var spanID [8]byte
	_, _ = rand.Read(spanID[:])
	return Span{
		TraceID:  context.TraceID,
		SpanID:   hex.EncodeToString(spanID[:]),
		ParentID: context.SpanID,
		Name:     name,
		Start:    time.Now().UTC(),
	}
}

func (s *Span) Finish() {
	if s.End.IsZero() {
		s.End = time.Now().UTC()
	}
}

func (s Span) Duration() time.Duration {
	return s.End.Sub(s.Start)
}

type Writer struct {
	mu   sync.Mutex
	file *os.File
	path string
}

func NewWriter(root string) (*Writer, error) {
	if root == "" {
		return nil, errors.New("telemetry: root is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, errors.New("telemetry: resolve root failed")
	}
	dir := filepath.Join(absolute, ".reassay")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, errors.New("telemetry: create data directory failed")
	}
	path := filepath.Join(dir, "traces.jsonl")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, errors.New("telemetry: open span journal failed")
	}
	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return nil, errors.New("telemetry: secure span journal failed")
	}
	return &Writer{file: file, path: path}, nil
}

func (w *Writer) Write(span Span) error {
	data, err := json.Marshal(span)
	if err != nil {
		return errors.New("telemetry: encode span failed")
	}
	data = append(data, '\n')
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return errors.New("telemetry: writer is closed")
	}
	n, err := w.file.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return errors.New("telemetry: write span failed")
	}
	if err := w.file.Sync(); err != nil {
		return errors.New("telemetry: sync span journal failed")
	}
	return nil
}

func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

type Exporter struct {
	mu       sync.Mutex
	endpoint string
	header   http.Header
	client   *http.Client
	enabled  bool
	queue    []Span
}

func NewExporter(endpoint string, enabled bool) *Exporter {
	return &Exporter{
		endpoint: strings.TrimRight(strings.TrimSpace(endpoint), "/"),
		header:   make(http.Header),
		client:   &http.Client{Timeout: 5 * time.Second},
		enabled:  enabled && endpoint != "",
	}
}

func (e *Exporter) Enabled() bool { return e.enabled }

func (e *Exporter) Enqueue(spans ...Span) {
	if !e.enabled {
		return
	}
	e.mu.Lock()
	e.queue = append(e.queue, spans...)
	e.mu.Unlock()
}

func (e *Exporter) Export(ctx context.Context, spans []Span) error {
	if !e.enabled || len(spans) == 0 {
		return nil
	}
	payload := map[string]any{
		"resourceSpans": []any{
			map[string]any{
				"scopeSpans": []any{
					map[string]any{
						"spans": spans,
					},
				},
			},
		},
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return errors.New("telemetry: encode export failed")
	}
	endpoint := e.endpoint + "/v1/traces"
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return errors.New("telemetry: build export request failed")
	}
	request.Header.Set("Content-Type", "application/json")
	for key, values := range e.header {
		for _, value := range values {
			request.Header.Add(key, value)
		}
	}
	response, err := e.client.Do(request)
	if err != nil {
		return errors.New("telemetry: export request failed")
	}
	defer func() { _ = response.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<16))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("telemetry: export returned status %d", response.StatusCode)
	}
	return nil
}

func (e *Exporter) Shutdown(ctx context.Context) error {
	if !e.enabled {
		return nil
	}
	e.mu.Lock()
	pending := e.queue
	e.queue = nil
	e.mu.Unlock()
	if len(pending) == 0 {
		return nil
	}
	deadline, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return e.Export(deadline, pending)
}
