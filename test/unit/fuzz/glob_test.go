package fuzz

import (
	"context"
	"errors"
	"strings"
	"testing"

	accessB "reassay/internal/alt/kernel/access"
	secretB "reassay/internal/alt/kernel/secret"
	secretA "reassay/internal/kernel/secret"
)

func matchSegmentReference(pattern, value string, question bool) bool {
	dp := make([]bool, len(value)+1)
	dp[0] = true
	for index := 0; index < len(pattern); index++ {
		next := make([]bool, len(value)+1)
		switch pattern[index] {
		case '*':
			next[0] = dp[0]
			for position := 1; position <= len(value); position++ {
				next[position] = dp[position] || next[position-1]
			}
		case '?':
			if question {
				for position := 1; position <= len(value); position++ {
					next[position] = dp[position-1]
				}
			} else {
				for position := 1; position <= len(value); position++ {
					next[position] = dp[position-1] && value[position-1] == '?'
				}
			}
		default:
			for position := 1; position <= len(value); position++ {
				next[position] = dp[position-1] && value[position-1] == pattern[index]
			}
		}
		dp = next
	}
	return dp[len(value)]
}

func globReference(pattern, value string, question bool) bool {
	patterns := strings.Split(pattern, "/")
	values := strings.Split(value, "/")
	dp := make([]bool, len(values)+1)
	dp[0] = true
	for _, segment := range patterns {
		next := make([]bool, len(values)+1)
		if segment == "**" {
			next[0] = dp[0]
			for index := 1; index <= len(values); index++ {
				next[index] = dp[index] || next[index-1]
			}
		} else {
			for index := 1; index <= len(values); index++ {
				next[index] = dp[index-1] && matchSegmentReference(segment, values[index-1], question)
			}
		}
		dp = next
	}
	return dp[len(values)]
}

func validBGlobInputs(pattern, value string) bool {
	if len(pattern) == 0 || len(pattern) > 256 || len(value) == 0 || len(value) > 4096 || strings.Contains(pattern, "\\") {
		return false
	}
	patterns := strings.Split(strings.Trim(pattern, "/"), "/")
	values := strings.Split(strings.Trim(value, "/"), "/")
	if len(patterns) > 16 {
		return false
	}
	for _, part := range patterns {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	for _, part := range values {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func FuzzSecretGlob(f *testing.F) {
	seeds := [][2]string{
		{"*", "api.openai.com"}, {"api.*.com", "api.openai.com"}, {"*.openai.com", "evil.openai.com"},
		{"a/*/b", "a/x/b"}, {"a/*/c", "a/x/c"},
		{"a/?/c", "a/x/c"}, {"é/🙂", "é/🙂"}, {"", ""}, {"../*", "../x"}, {"a//b", "a//b"},
	}
	for _, seed := range seeds {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, pattern, value string) {
		if len(pattern) > 128 || len(value) > 128 || strings.Count(pattern, "*") > 3 || strings.Count(pattern, "?") > 4 {
			return
		}
		gotA := secretA.GlobMatch(pattern, value)
		wantA := globReference(pattern, value, true)
		if gotA != wantA {
			t.Fatalf("A glob %q %q = %v want %v", pattern, value, gotA, wantA)
		}
		if secretA.MatchGlob(pattern, value) != gotA || secretA.MatchPathGlob(pattern, value) != gotA {
			t.Fatalf("A glob aliases disagree for %q %q", pattern, value)
		}
		if validBGlobInputs(pattern, value) {
			gotB := accessB.MatchPathGlobLinear(pattern, value)
			wantB := globReference(strings.Trim(pattern, "/"), strings.Trim(value, "/"), false)
			if gotB != wantB {
				t.Fatalf("B glob %q %q = %v want %v", pattern, value, gotB, wantB)
			}
		}
	})
}

func TestSecretGlobTable(t *testing.T) {
	cases := []struct {
		pattern string
		value   string
		wantA   bool
		wantB   bool
	}{
		{"*", "api.openai.com", true, true},
		{"api.*.com", "api.openai.com", true, true},
		{"*.openai.com", "evil.openai.com", true, true},
		{"a/**/b", "a/x/y/b", true, true},
		{"a/**/**/**/**/**/b", "a/b", true, true},
		{"a/*/b", "a/x/b", true, true},
		{"a/*/b", "a/x/y/b", false, false},
		{"a/?/c", "a/x/c", true, false},
		{"é/🙂", "é/🙂", true, true},
		{"", "", true, false},
		{"../*", "../x", true, false},
		{"a//b", "a//b", true, false},
	}
	for _, test := range cases {
		t.Run(test.pattern+"_"+test.value, func(t *testing.T) {
			if got := secretA.GlobMatch(test.pattern, test.value); got != test.wantA {
				t.Fatalf("A glob = %v want %v", got, test.wantA)
			}
			if got := accessB.MatchPathGlobLinear(test.pattern, test.value); got != test.wantB {
				t.Fatalf("B glob = %v want %v", got, test.wantB)
			}
		})
	}
}

func normalizedVaultHost(value string) (string, bool) {
	if value == "" || len(value) > 253 || strings.TrimSpace(value) != value {
		return "", false
	}
	host := strings.ToLower(strings.TrimSuffix(value, "."))
	if host == "" || strings.ContainsAny(host, "/\\:@?#*[]\x00\r\n\t ") {
		return "", false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for index := 0; index < len(label); index++ {
			character := label[index]
			if !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '-') {
				return "", false
			}
		}
	}
	return host, true
}

func FuzzSecretVaultHostGlob(f *testing.F) {
	vaultA := secretA.NewVault()
	if err := vaultA.Register(secretA.Secret{ID: "sec_exact", Name: "exact", Value: "exact-secret", Host: "api.openai.com"}); err != nil {
		f.Fatal(err)
	}
	if err := vaultA.Register(secretA.Secret{ID: "sec_wild", Name: "wild", Value: "wild-secret", Hosts: []string{"*.openai.com"}}); err != nil {
		f.Fatal(err)
	}
	vaultB, err := secretB.OpenVault(f.TempDir())
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() {
		if err := vaultB.Close(); err != nil {
			f.Errorf("close B vault: %v", err)
		}
	})
	caller := accessB.Owner("vault-fuzz")
	if _, err := vaultB.Put(context.Background(), caller, "exact", "openai", []string{"api.openai.com"}, map[string]string{"api_key": "exact-secret"}); err != nil {
		f.Fatal(err)
	}
	if _, err := vaultB.Put(context.Background(), caller, "wild", "openai", []string{"*.openai.com"}, map[string]string{"api_key": "wild-secret"}); err != nil {
		f.Fatal(err)
	}
	for _, seed := range []string{"api.openai.com", "API.OPENAI.COM.", "evil.openai.com", "evil.com", "api.openai.com.evil.com", ".OPENAI.COM", "", "localhost", "127.0.0.1"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if len(value) > 253 {
			return
		}
		host, valid := normalizedVaultHost(value)
		allowExact := valid && host == "api.openai.com"
		allowWild := valid && len(host) > len(".openai.com") && strings.HasSuffix(host, ".openai.com")
		for _, item := range []struct {
			id     string
			secret string
			allow  bool
			ref    secretB.SecretRef
		}{{"sec_exact", "exact-secret", allowExact, secretB.SecretRef{Name: "exact", Key: "api_key"}}, {"sec_wild", "wild-secret", allowWild, secretB.SecretRef{Name: "wild", Key: "api_key"}}} {
			resolved, err := vaultA.Resolve(value, item.id)
			if item.allow {
				if err != nil || resolved != item.secret {
					t.Fatalf("A vault rejected %q for %q: %v", value, item.id, err)
				}
			} else if err == nil || resolved != "" {
				t.Fatalf("A vault exposed %q to %q", item.secret, value)
			}
			resolved, err = vaultB.ResolveForEgress(context.Background(), caller, item.ref, "https://"+value+"/v1")
			if item.allow {
				if err != nil || resolved != item.secret {
					t.Fatalf("B vault rejected %q for %q: %v", value, item.ref.Name, err)
				}
			} else if err == nil || resolved != "" {
				t.Fatalf("B vault exposed %q to %q", item.secret, value)
			}
		}
	})
}

func TestSecretVaultHostPinning(t *testing.T) {
	vaultA := secretA.NewVault()
	if err := vaultA.Register(secretA.Secret{ID: "sec_test", Name: "main", Value: "vault-secret", Host: "api.openai.com"}); err != nil {
		t.Fatal(err)
	}
	vaultB, err := secretB.OpenVault(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := vaultB.Close(); err != nil {
			t.Errorf("close B vault: %v", err)
		}
	})
	caller := accessB.Owner("vault-test")
	if _, err := vaultB.Put(context.Background(), caller, "main", "openai", []string{"api.openai.com"}, map[string]string{"api_key": "vault-secret"}); err != nil {
		t.Fatal(err)
	}
	ref := secretB.SecretRef{Name: "main", Key: "api_key"}
	cases := []struct {
		host  string
		allow bool
	}{
		{"api.openai.com", true},
		{"API.OPENAI.COM.", true},
		{"evil.com", false},
		{"api.openai.com.evil.com", false},
		{"evil.api.openai.com", false},
	}
	for _, test := range cases {
		t.Run(test.host, func(t *testing.T) {
			value, err := vaultA.Resolve(test.host, "sec_test")
			if test.allow {
				if err != nil || value != "vault-secret" {
					t.Fatalf("A resolve = %q, %v", value, err)
				}
			} else if !errors.Is(err, secretA.ErrNotFound) || value != "" {
				t.Fatalf("A exposed secret to %q: %q, %v", test.host, value, err)
			}
			err = vaultB.ValidateRef(context.Background(), caller, ref, "https://"+test.host+"/v1")
			if test.allow && err != nil {
				t.Fatalf("B rejected pinned host %q: %v", test.host, err)
			}
			if !test.allow && !errors.Is(err, secretB.ErrHostMismatch) {
				t.Fatalf("B allowed host %q: %v", test.host, err)
			}
		})
	}
}
