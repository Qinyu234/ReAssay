package hybrid

import (
	"fmt"
	"strings"
	"testing"
)

func TestHybridTransportHealthAndHost(t *testing.T) {
	steps := []step{
		{name: "health", method: "GET", path: literalPath("/api/health"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "status", "ok")
			expectField(t, res, "version", hybridVersion)
			if _, ok := field(res, "time"); !ok {
				t.Errorf("health time missing in %s", trimBody(res.body))
			}
		}},
		{name: "system", method: "GET", path: literalPath("/api/system"), wantStatus: 200, check: func(t *testing.T, s *session, res response) {
			expectField(t, res, "version", hybridVersion)
			expectField(t, res, "token_required", true)
		}},
		{name: "host_missing", method: "GET", path: literalPath("/api/health"), noHost: true, wantStatus: 0, check: func(t *testing.T, s *session, res response) {
			if res.status != 400 && res.status != 403 {
				t.Errorf("missing host should be rejected, got %d", res.status)
			}
		}},
		{name: "host_foreign", method: "GET", path: literalPath("/api/health"), host: "evil.example:8080", wantStatus: 403, wantCode: "forbidden"},
		{name: "host_localhost", method: "GET", path: literalPath("/api/health"), host: "localhost:8080", wantStatus: 200},
		{name: "host_loopback_v4", method: "GET", path: literalPath("/api/health"), host: "127.0.0.1:8080", wantStatus: 200},
		{name: "host_loopback_v6", method: "GET", path: literalPath("/api/health"), host: "[::1]:8080", wantStatus: 200},
		{name: "host_bare_v6_rejected", method: "GET", path: literalPath("/api/health"), host: "::1", wantStatus: 403},
		{name: "host_port_zero_rejected", method: "GET", path: literalPath("/api/health"), host: "127.0.0.1:0", wantStatus: 403},
		{name: "host_localhost_suffix_rejected", method: "GET", path: literalPath("/api/health"), host: "localhost.evil.example", wantStatus: 403},
	}
	runScenario(t, "transport_health_host", rawA, rawB, steps)
}

func TestHybridTransportAuth(t *testing.T) {
	steps := []step{
		{name: "missing_credentials", method: "GET", path: literalPath("/api/health"), noAuth: true, wantStatus: 401, wantCode: "unauthorized"},
		{name: "wrong_bearer", method: "GET", path: literalPath("/api/health"), noAuth: true, headers: map[string]string{"Authorization": "Bearer wrong-token"}, wantStatus: 401, wantCode: "unauthorized"},
		{name: "wrong_header", method: "GET", path: literalPath("/api/health"), noAuth: true, headers: map[string]string{"X-ReAssay-Token": "wrong-token"}, wantStatus: 401, wantCode: "unauthorized"},
		{name: "valid_bearer", method: "GET", path: literalPath("/api/health"), wantStatus: 200},
		{name: "valid_header", method: "GET", path: literalPath("/api/health"), noAuth: true, headers: map[string]string{"X-ReAssay-Token": hybridToken}, wantStatus: 200},
		{name: "lowercase_scheme", method: "GET", path: literalPath("/api/health"), noAuth: true, headers: map[string]string{"Authorization": "bearer " + hybridToken}, wantStatus: 200},
		{name: "invalid_non_bearer_scheme", method: "GET", path: literalPath("/api/health"), noAuth: true, headers: map[string]string{"Authorization": "Basic " + hybridToken}, wantStatus: 401, wantCode: "unauthorized"},
		{name: "extra_space_rejected", method: "GET", path: literalPath("/api/health"), noAuth: true, headers: map[string]string{"Authorization": "Bearer  " + hybridToken}, wantStatus: 401, wantCode: "unauthorized"},
	}
	runScenario(t, "transport_auth", rawA, rawB, steps)
}

func TestHybridTransportStrictJSON(t *testing.T) {
	valid := func(s *session) string {
		return requestBody(map[string]string{"name": "json-work", "root": s.impl.work})
	}
	steps := []step{
		{name: "valid", method: "POST", path: literalPath("/api/workspaces"), body: valid, wantStatus: 201},
		{name: "unknown_field", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return fmt.Sprintf(`{"name":"x","root":%q,"surprise":1}`, s.impl.work)
		}, wantStatus: 400, wantCode: "invalid_input"},
		{name: "trailing_value", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return fmt.Sprintf(`{"name":"x","root":%q} {}`, s.impl.work)
		}, wantStatus: 400, wantCode: "invalid_input"},
		{name: "oversized_body", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return fmt.Sprintf(`{"name":"x","root":%q,"pad":%q}`, s.impl.work, strings.Repeat("a", (1<<20)+16))
		}, wantStatus: 413, wantCode: "too_large"},
		{name: "wrong_type", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return fmt.Sprintf(`{"name":123,"root":%q}`, s.impl.work)
		}, wantStatus: 400, wantCode: "invalid_input"},
		{name: "duplicate_key", method: "POST", path: literalPath("/api/workspaces"), body: func(s *session) string {
			return fmt.Sprintf(`{"name":"first","name":"second","root":%q}`, s.impl.work2)
		}, wantStatus: 400, wantCode: "invalid_input"},
		{name: "array_body", method: "POST", path: literalPath("/api/workspaces"), body: bodyOf(`[]`), wantStatus: 400, wantCode: "invalid_input"},
	}
	runScenario(t, "transport_strict_json", rawA, rawB, steps)
}

func literalPath(path string) func(*session) string {
	return func(*session) string { return path }
}
