package fuzz

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func validFuzzPort(value string) bool {
	if value == "" {
		return false
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	port, err := strconv.Atoi(value)
	return err == nil && port > 0 && port <= 65535
}

func specHostAllowed(host string) bool {
	if host == "" || strings.TrimSpace(host) != host || strings.ContainsAny(host, "/\\@") {
		return false
	}
	for index := 0; index < len(host); index++ {
		if host[index] <= 0x20 || host[index] == 0x7f {
			return false
		}
	}
	if strings.HasPrefix(host, "[") {
		if host == "[::1]" {
			return true
		}
		hostname, port, err := net.SplitHostPort(host)
		return err == nil && hostname == "::1" && validFuzzPort(port)
	}
	if strings.Contains(host, "]") || strings.Count(host, ":") > 1 {
		return false
	}
	hostname := host
	if strings.Contains(host, ":") {
		var port string
		hostname, port, _ = strings.Cut(host, ":")
		if !validFuzzPort(port) {
			return false
		}
	}
	if strings.HasSuffix(hostname, ".") {
		return false
	}
	hostname = strings.ToLower(hostname)
	if hostname == "localhost" {
		return true
	}
	ip := net.ParseIP(hostname)
	return ip != nil && ip.Equal(net.ParseIP("127.0.0.1"))
}

func FuzzHostHeader(f *testing.F) {
	for _, seed := range []string{"127.0.0.1", "localhost", "LOCALHOST", "[::1]", "[::1]:8787", "evil.com", "127.0.0.1.evil.com", "localhost:80:90", "localhost:65536", "localhost:abc", "[::2]", "::1", "localhost@evil.com", "localhost/path"} {
		f.Add(seed)
	}
	backends := []*fuzzBackend{newFuzzBackend(f, "A"), newFuzzBackend(f, "B")}
	f.Fuzz(func(t *testing.T, host string) {
		if len(host) > 512 {
			return
		}
		for _, backend := range backends {
			request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			request.Header.Set("Authorization", "Bearer "+backend.token)
			request.Host = host
			recorder := httptest.NewRecorder()
			backend.handler.ServeHTTP(recorder, request)
			response := fuzzResponse{status: recorder.Code, body: recorder.Body.Bytes(), header: recorder.Header()}
			if response.status == http.StatusOK {
				if !specHostAllowed(host) {
					t.Fatalf("%s accepted foreign Host %q", backend.name, host)
				}
				continue
			}
			if response.status != http.StatusBadRequest && response.status != http.StatusForbidden {
				assertFuzzErrorSafe(t, backend, response)
				t.Fatalf("%s Host status %d", backend.name, response.status)
			}
			assertFuzzErrorSafe(t, backend, response)
		}
	})
}

func TestHostHeaderTable(t *testing.T) {
	cases := []struct {
		host  string
		allow bool
	}{
		{"127.0.0.1", true},
		{"127.0.0.1:8787", true},
		{"localhost", true},
		{"LOCALHOST", true},
		{"localhost.", false},
		{"[::1]", true},
		{"[::1]:8787", true},
		{"evil.com", false},
		{"127.0.0.1.evil.com", false},
		{"localhost:80:90", false},
		{"localhost:65536", false},
		{"[::2]", false},
		{"localhost@evil.com", false},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			backend := newFuzzBackend(t, name)
			for _, test := range cases {
				t.Run(test.host, func(t *testing.T) {
					request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
					request.Header.Set("Authorization", "Bearer "+backend.token)
					request.Host = test.host
					recorder := httptest.NewRecorder()
					backend.handler.ServeHTTP(recorder, request)
					response := fuzzResponse{status: recorder.Code, body: recorder.Body.Bytes(), header: recorder.Header()}
					if test.allow && response.status != http.StatusOK {
						t.Fatalf("allowed Host returned %d: %s", response.status, response.body)
					}
					if !test.allow && response.status != http.StatusBadRequest && response.status != http.StatusForbidden {
						t.Fatalf("foreign Host returned %d: %s", response.status, response.body)
					}
				})
			}
		})
	}
}

func FuzzStrictJSONHTTP(f *testing.F) {
	seeds := []string{
		`{"expected_seq":0,"kind":"note","content":"x"}`,
		`{"expected_seq":0,"kind":"note","content":"x","unknown":1}`,
		`{"expected_seq":0,"kind":"note","content":"x"} {}`,
		`{"expected_seq":0,"expected_seq":1,"kind":"note","content":"x"}`,
		`{"expected_seq":NaN,"kind":"note","content":"x"}`,
		`{"expected_seq":Infinity,"kind":"note","content":"x"}`,
		`null`, `[]`, `{`, ``,
	}
	for _, seed := range seeds {
		f.Add([]byte(seed))
	}
	backends := []*fuzzBackend{newFuzzBackend(f, "A"), newFuzzBackend(f, "B")}
	endpoint := "/api/sessions/ses_00000000000000000000000000000000/append"
	f.Fuzz(func(t *testing.T, body []byte) {
		if len(body) > 64<<10 {
			return
		}
		for _, backend := range backends {
			before := backend.journalSize(t)
			response := backend.authorized(t, http.MethodPost, endpoint, body)
			if response.status != http.StatusBadRequest && response.status != http.StatusNotFound {
				assertFuzzErrorSafe(t, backend, response)
				t.Fatalf("%s JSON status %d", backend.name, response.status)
			}
			assertFuzzErrorSafe(t, backend, response)
			if after := backend.journalSize(t); after != before {
				t.Fatalf("%s JSON rejection mutated journal", backend.name)
			}
		}
	})
}

func TestStrictJSONTable(t *testing.T) {
	cases := []struct {
		body   string
		status int
	}{
		{`{"expected_seq":0,"kind":"note","content":"x"}`, http.StatusNotFound},
		{`{"expected_seq":0,"kind":"note","content":"x","unknown":1}`, http.StatusBadRequest},
		{`{"expected_seq":0,"kind":"note","content":"x"} {}`, http.StatusBadRequest},
		{`{"expected_seq":NaN,"kind":"note","content":"x"}`, http.StatusBadRequest},
		{`{"expected_seq":Infinity,"kind":"note","content":"x"}`, http.StatusBadRequest},
		{`null`, http.StatusBadRequest},
		{`[]`, http.StatusBadRequest},
		{`{`, http.StatusBadRequest},
		{``, http.StatusBadRequest},
	}
	for _, name := range []string{"A", "B"} {
		t.Run(name, func(t *testing.T) {
			backend := newFuzzBackend(t, name)
			for index, test := range cases {
				t.Run(strconv.Itoa(index), func(t *testing.T) {
					before := backend.journalSize(t)
					response := backend.authorized(t, http.MethodPost, "/api/sessions/ses_00000000000000000000000000000000/append", []byte(test.body))
					if response.status != test.status {
						t.Fatalf("status %d want %d: %s", response.status, test.status, response.body)
					}
					assertFuzzErrorSafe(t, backend, response)
					if after := backend.journalSize(t); after != before {
						t.Fatal("rejected JSON mutated journal")
					}
				})
			}
		})
	}
}
