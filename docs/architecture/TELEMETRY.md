# Telemetry Contract

Status: module 7 implementation contract. Telemetry is observational evidence,
never authoritative Session or Workspace history.

## 1. Technology

Use the OpenTelemetry Trace API and SDK. Propagate W3C Trace Context. Keep local
JSONL span evidence and optionally export OTLP/HTTP when explicitly configured.

Authoritative operation outcomes remain in the journal even if tracing is
disabled, sampled out, or export fails.

## 2. Package API

```go
package telemetry

type Options struct {
    Dir            string
    ServiceName    string
    ServiceVersion string
    OTLPEndpoint   string
    OTLPHeaders    map[string]string // already resolved by process config; never log
    SamplingRatio  float64
}

type Recorder struct { /* private */ }

func New(ctx context.Context, in Options) (*Recorder, error)
func (r *Recorder) Tracer() trace.Tracer
func (r *Recorder) Inject(ctx context.Context) string
func (r *Recorder) Extract(ctx context.Context, traceparent string) context.Context
func (r *Recorder) Shutdown(ctx context.Context) error
```

- `New` creates a private `sdktrace.TracerProvider`; it does not mutate the
  process-global OpenTelemetry provider.
- The local exporter is always enabled and writes `traces.jsonl` with mode 0600.
- OTLP/HTTP is enabled only when `OTLPEndpoint` is a nonempty HTTPS URL, except
  loopback HTTP used for local collectors.
- Sampling defaults to 1.0 for local development and must be in `[0,1]` when set.
- `Inject` and `Extract` use a private `propagation.TraceContext` instance.
- `Shutdown` flushes local and optional remote processors with a bounded context.

## 3. Local span format

One JSON object per line:

```json
{
  "trace_id": "...",
  "span_id": "...",
  "parent_span_id": "...",
  "name": "session.send",
  "kind": "server",
  "start_time_unix_nano": 0,
  "end_time_unix_nano": 0,
  "status": "ok|error|unset",
  "attributes": {}
}
```

The local exporter filters attributes before serialization. Only this allowlist
is accepted:

- `session.id`, `turn.id`, `workspace.id`, `operation.id`;
- `configuration.id`, `configuration.revision`;
- `provider`, `model`;
- `http.method`, `http.route`, `http.status_code`;
- `outcome`, `error.type`.

Prompts, message content, file content, host paths, command source, backup paths,
tokens, authorization headers, environment variable values, and raw provider
responses are forbidden.

Span names and attribute keys are code-owned. User input never becomes a span
name or unrestricted attribute key.

## 4. Instrumentation boundaries

- HTTP middleware: one server span per API request using route template, not raw
  path IDs.
- Session send: child spans for context construction, provider request, and tool
  execution.
- Workspace execute: child span for composite execution and optional child spans
  for atoms, with no command text or paths as attributes.
- Provider adapter: span attributes may include provider and model only.
- Errors: record sanitized `error.type` and status; no exception message unless
  it is a code-owned category.

## 5. Failure behavior

- Local exporter write failures are reported through the SDK's error handler but
  never change a business operation's result.
- OTLP export uses a batch processor with bounded queue and batch size. Export
  failure never blocks authoritative journal appends.
- Shutdown has a bounded timeout; unresolved export is reported in diagnostics,
  not misrepresented as successful delivery.

## 6. Required tests

- Private provider does not alter global OpenTelemetry state.
- W3C traceparent inject/extract roundtrip, malformed and future-version headers.
- Local exporter writes valid NDJSON and filters forbidden attributes/events.
- Sampling ratio boundaries and parent-based behavior.
- OTLP disabled by default; endpoint validation; headers never logged.
- Shutdown flush and bounded timeout behavior using test exporters.
- Trace IDs correlate Session/Turn/Workspace IDs without copying content.
