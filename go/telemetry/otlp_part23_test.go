package telemetry

func (__ractx *_raa29253c4Ctx) _raa29253c4Step2() {
	__ractx.v2 = []struct {
		name     string
		env      map[string]string
		endpoint string
		disabled string
		headers  map[string]string
	}{{name: "langfuse takes precedence over generic OTLP",
		env: map[string]string{"LANGFUSE_PUBLIC_KEY": "pk",
			"LANGFUSE_SECRET_KEY": "sk", "LANGFUSE_HOST": "https://lf.example/",
			"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "https://collector.example/v1/traces"},
		endpoint: "https://lf.example/api/public/otel/v1/traces",
		headers: map[string]string{"Authorization": __ractx.v1,
			"x-langfuse-ingestion-version": "4"}}, {name: "langfuse default host",
		env: map[string]string{"LANGFUSE_PUBLIC_KEY": "pk",
			"LANGFUSE_SECRET_KEY": "sk"},
		endpoint: "https://cloud.langfuse.com/api/public/otel/v1/traces",
		headers:  map[string]string{"Authorization": __ractx.v1}},
		{name: "traces endpoint takes precedence over the generic endpoint",
			env: map[string]string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": "http://traces.example:4318",
				"OTEL_EXPORTER_OTLP_ENDPOINT": "http://generic.example:4318"},
			endpoint: "http://traces.example:4318/v1/traces"},
		{name: "a complete endpoint does not get the path appended again",
			env:      map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318/v1/traces/"},
			endpoint: "http://collector.example:4318/v1/traces"},
		{name: "headers are parsed and traces headers take precedence",
			env: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318",
				"OTEL_EXPORTER_OTLP_TRACES_HEADERS": "x-api-key=abc, x-team=blue",
				"OTEL_EXPORTER_OTLP_HEADERS":        "x-api-key=def,x-other=no"},
			endpoint: "http://collector.example:4318/v1/traces",
			headers:  map[string]string{"x-api-key": "abc", "x-team": "blue"}},
		{name: "an empty Authorization does not override Langfuse",
			env: map[string]string{"LANGFUSE_PUBLIC_KEY": "pk",
				"LANGFUSE_SECRET_KEY":               "sk",
				"OTEL_EXPORTER_OTLP_TRACES_HEADERS": "Authorization=,x-extra=1"},
			endpoint: "https://cloud.langfuse.com/api/public/otel/v1/traces",
			headers: map[string]string{"Authorization": __ractx.v1,
				"x-extra": "1"}}, {name: "no configuration means no remote",
			env: map[string]string{}, endpoint: ""},
		{name: "grpc degrades with a stated reason",
			env: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318",
				"OTEL_EXPORTER_OTLP_PROTOCOL": "grpc"}, endpoint: "",
			disabled: "grpc"}, {name: "http/protobuf does not pretend to be JSON",
			env: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "http://collector.example:4318",
				"OTEL_EXPORTER_OTLP_PROTOCOL": "http/protobuf"}, endpoint: "",
			disabled: "http/protobuf"}, {name: "an invalid endpoint reports a reason",
			env: map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": "not-a-url"}, endpoint: "", disabled: "URL"}}
}
func (__ractx *_raa29253c4Ctx) _raa29253c4RangeValue4() {
	__ractx.t5 = __ractx.v2
}
