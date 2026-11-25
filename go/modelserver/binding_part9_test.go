package modelserver_test

import (
	"net/http"
	"reassay/configuration"
	"reassay/modelserver"
	"strings"
	"testing"
)

func _ra6af25edcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConfigurationBindingErrors(t *testing.T) {
	t.Run("digest mismatch", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, store := openConfigurations(t)
		id, revision, _ := createConfiguration(t, store,
			configuration.Revision{Provider: vendor.URL(), Model: "config-model"})
		server, front := newBindingServer(t, vendor, path)
		body := map[string]any{"id": "req-digest-mismatch",
			"configuration": map[string]any{"id": id, "revision": revision.Revision,
				"digest": strings.Repeat("0", 64)}, "messages": []any{map[string]any{"role": "user", "text": "hello"}}}
		response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
		if response.StatusCode != http.StatusConflict {
			t.Fatalf("status code %d, want 409: %s", response.StatusCode, raw)
		}
		if vendor.last().hits != 0 {
			t.Fatal("requests with a mismatched digest should not reach the vendor")
		}
	})
	t.Run("unknown configuration", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, _ := openConfigurations(t)
		server, front := newBindingServer(t, vendor, path)
		body := map[string]any{"id": "req-missing-config",
			"configuration": map[string]any{"id": "configuration_missing",
				"revision": 0}, "messages": []any{map[string]any{"role": "user", "text": "hello"}}}
		response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("status code %d, want 404: %s", response.StatusCode, raw)
		}
	})
	t.Run("provider or model mismatch", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, store := openConfigurations(t)
		id, revision, digest := createConfiguration(t, store,
			configuration.Revision{Provider: vendor.URL(), Model: "config-model"})
		server, front := newBindingServer(t, vendor, path)
		for _, extra := range []map[string]any{{"provider": "https://example.invalid/v1"}, {"model": "other-model"}} {
			body := map[string]any{"id": modelserver.NewRequestID(),
				"configuration": map[string]any{"id": id, "revision": revision.Revision,
					"digest": digest}, "messages": []any{map[string]any{"role": "user", "text": "hello"}}}
			for key, value := range extra {
				body[key] = value
			}
			response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
			if response.StatusCode != http.StatusConflict {
				t.Fatalf("request %v: status code %d, want 409: %s", extra, response.StatusCode, raw)
			}
		}
		if vendor.last().hits != 0 {
			t.Fatal("requests with a mismatched provider/model should not reach the vendor")
		}
	})
	t.Run("bad context digest", func(t *testing.T) {
		vendor := newFakeVendor(t)
		path, _ := openConfigurations(t)
		server, front := newBindingServer(t, vendor, path)
		for _, digest := range []string{"abc", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
			body := map[string]any{"id": modelserver.NewRequestID(),
				"provider": vendor.URL(), "model": "fake-1", "context_digest": digest,
				"messages": []any{map[string]any{"role": "user", "text": "hello"}}}
			response, raw := postJSON(t, front, server.Token(), "/v1/chat", body)
			if response.StatusCode != http.StatusBadRequest {
				t.Fatalf("context_digest %q: status code %d, want 400: %s", digest, response.StatusCode, raw)
			}
		}
		if vendor.last().hits != 0 {
			t.Fatal("a bad context_digest should not reach the vendor")
		}
	})
}
func TestCatalogFiltersToolsInRequestOrder(t *testing.T) {
	__ractx := &_ra8cb6fde9Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8cb6fde9RecoverReturn(value)
	}()
	defer func() {
		_ra8cb6fde9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
