package adversarial

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestStrictJSONRequestAttacks(t *testing.T) {
	deep := strings.Repeat("[", 128) + "0" + strings.Repeat("]", 128)
	cases := []struct {
		name   string
		body   []byte
		status int
	}{
		{"empty", nil, http.StatusBadRequest},
		{"null", []byte(`null`), http.StatusBadRequest},
		{"array", []byte(`[]`), http.StatusBadRequest},
		{"string", []byte(`"x"`), http.StatusBadRequest},
		{"truncated", []byte(`{"expected_seq":0`), http.StatusBadRequest},
		{"unknown", []byte(`{"expected_seq":0,"kind":"note","content":"x","unknown":1}`), http.StatusBadRequest},
		{"trailing_object", []byte(`{"expected_seq":0,"kind":"note","content":"x"} {}`), http.StatusBadRequest},
		{"trailing_number", []byte(`{"expected_seq":0,"kind":"note","content":"x"} 1`), http.StatusBadRequest},
		{"nan", []byte(`{"expected_seq":NaN,"kind":"note","content":"x"}`), http.StatusBadRequest},
		{"infinity", []byte(`{"expected_seq":Infinity,"kind":"note","content":"x"}`), http.StatusBadRequest},
		{"negative_infinity", []byte(`{"expected_seq":-Infinity,"kind":"note","content":"x"}`), http.StatusBadRequest},
		{"duplicate_expected", []byte(`{"expected_seq":0,"expected_seq":1,"kind":"note","content":"x"}`), http.StatusBadRequest},
		{"duplicate_kind", []byte(`{"expected_seq":0,"kind":"note","kind":"note","content":"x"}`), http.StatusBadRequest},
		{"nested_duplicate", []byte(`{"expected_seq":0,"kind":"note","content":"x","extra":{"a":1,"a":2}}`), http.StatusBadRequest},
		{"deep_nesting", []byte(`{"expected_seq":0,"kind":"note","content":"x","extra":` + deep + `}`), http.StatusBadRequest},
		{"oversized", []byte(`{"expected_seq":0,"kind":"note","content":"` + strings.Repeat("x", 1<<20) + `"}`), http.StatusRequestEntityTooLarge},
		{"valid_missing_session", []byte(`{"expected_seq":0,"kind":"note","content":"x"}`), http.StatusNotFound},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodPost, "/api/sessions/ses_00000000000000000000000000000000/append", test.body)
					requireError(t, b, value, test.status, "")
					requireJournalUnchanged(t, b, before)
					if strings.Contains(string(value.body), adversarialToken) || strings.Contains(string(value.body), b.root) {
						t.Fatal("JSON error leaked sensitive data")
					}
				})
			}
		})
	}
}

func TestConfigurationJSONAttacks(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"duplicate_provider", `{"name":"x","revision":{"provider":{"provider":"mock"},"provider":{"provider":"mock"},"tools":{}}}`},
		{"duplicate_temperature", `{"name":"x","revision":{"provider":{"provider":"mock","temperature":0,"temperature":1},"tools":{}}}`},
		{"unknown_revision_field", `{"name":"x","revision":{"provider":{"provider":"mock"},"tools":{},"extra":1}}`},
		{"trailing", `{"name":"x","revision":{"provider":{"provider":"mock"},"tools":{}}} {}`},
		{"nan", `{"name":"x","revision":{"provider":{"provider":"mock","temperature":NaN},"tools":{}}}`},
		{"overflow_position", `{"name":"x","revision":{"provider":{"provider":"mock"},"tools":{}},"position":9223372036854775808}`},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			for _, test := range cases {
				t.Run(test.name, func(t *testing.T) {
					before := journalSnapshot(t, b)
					value := b.api(t, http.MethodPost, "/api/configurations", []byte(test.body))
					if value.status < 400 || value.status >= 500 {
						t.Fatalf("invalid configuration accepted: %d %s", value.status, value.body)
					}
					assertSafeError(t, b, value)
					requireJournalUnchanged(t, b, before)
				})
			}
		})
	}
}

func TestJSONErrorMessageDoesNotReflectInput(t *testing.T) {
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			b := newBackend(t, name)
			marker := "sensitive-marker-" + adversarialToken
			body := []byte(fmt.Sprintf(`{"expected_seq":0,"kind":"note","content":"%s","unknown":"%s"}`, marker, b.root))
			value := b.api(t, http.MethodPost, "/api/sessions/ses_00000000000000000000000000000000/append", body)
			requireError(t, b, value, http.StatusBadRequest, "invalid_input")
			if strings.Contains(string(value.body), marker) || strings.Contains(string(value.body), b.root) {
				t.Fatal("error reflected request input")
			}
		})
	}
}
