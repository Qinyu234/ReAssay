package secret

import (
	"errors"
	"strings"
	"sync"
)

var (
	ErrNotFound = errors.New("secret: not found")
	ErrConflict = errors.New("secret: already registered")
	ErrInvalid  = errors.New("secret: invalid input")
)

type Secret struct {
	ID     string
	Name   string
	Value  string
	Host   string
	Hosts  []string
	Pattern string
}

type entry struct {
	secret Secret
	hosts  []string
}

type Vault struct {
	mu      sync.RWMutex
	entries map[string]entry
}

func NewVault() *Vault {
	return &Vault{entries: make(map[string]entry)}
}

func (v *Vault) Register(secret Secret) error {
	id := strings.TrimSpace(secret.ID)
	if id == "" {
		return ErrInvalid
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, exists := v.entries[id]; exists {
		return ErrConflict
	}
	e := entry{secret: secret}
	if secret.Host != "" {
		e.hosts = append(e.hosts, secret.Host)
	}
	for _, host := range secret.Hosts {
		if host != "" {
			e.hosts = append(e.hosts, host)
		}
	}
	v.entries[id] = e
	return nil
}

func (v *Vault) RegisterSecret(secret Secret) error {
	return v.Register(secret)
}

func (v *Vault) Resolve(host, id string) (string, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	e, ok := v.entries[id]
	if !ok {
		return "", ErrNotFound
	}
	if !hostAllowed(e.hosts, host) {
		return "", ErrNotFound
	}
	if e.secret.Pattern != "" && !GlobMatch(e.secret.Pattern, id) {
		return "", ErrNotFound
	}
	return e.secret.Value, nil
}

func (v *Vault) ResolveName(host, name string) (string, error) {
	v.mu.RLock()
	id := ""
	for key, e := range v.entries {
		if e.secret.Name == name && hostAllowed(e.hosts, host) {
			id = key
			break
		}
	}
	v.mu.RUnlock()
	if id == "" {
		return "", ErrNotFound
	}
	return v.Resolve(host, id)
}

func normalizeVaultHost(value string) (string, bool) {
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

func hostAllowed(hosts []string, host string) bool {
	if len(hosts) == 0 {
		return true
	}
	host, valid := normalizeVaultHost(host)
	if !valid {
		return false
	}
	for _, pinned := range hosts {
		pinned = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(pinned), "."))
		if pinned == "" {
			continue
		}
		if strings.HasPrefix(pinned, "*.") {
			suffix := pinned[1:]
			if _, suffixValid := normalizeVaultHost(strings.TrimPrefix(suffix, ".")); !suffixValid {
				continue
			}
			if len(host) > len(suffix) && strings.HasSuffix(host, suffix) {
				return true
			}
			continue
		}
		if normalizedPin, pinValid := normalizeVaultHost(pinned); pinValid && host == normalizedPin {
			return true
		}
	}
	return false
}

func MatchGlob(pattern, value string) bool {
	return GlobMatch(pattern, value)
}

func MatchPathGlob(pattern, value string) bool {
	return GlobMatch(pattern, value)
}

func GlobMatch(pattern, value string) bool {
	segments := collapseStars(strings.Split(pattern, "/"))
	parts := strings.Split(value, "/")
	n := len(segments)
	m := len(parts)
	dp := make([][]bool, n+1)
	for i := range dp {
		dp[i] = make([]bool, m+1)
	}
	dp[0][0] = true
	for i := 1; i <= n; i++ {
		for j := 0; j <= m; j++ {
			if segments[i-1] == "**" {
				dp[i][j] = dp[i-1][j] || (j > 0 && dp[i][j-1])
				continue
			}
			if j == 0 || !dp[i-1][j-1] {
				continue
			}
			dp[i][j] = matchSegment(segments[i-1], parts[j-1])
		}
	}
	return dp[n][m]
}

func collapseStars(segments []string) []string {
	out := make([]string, 0, len(segments))
	for _, segment := range segments {
		if segment == "**" && len(out) > 0 && out[len(out)-1] == "**" {
			continue
		}
		out = append(out, segment)
	}
	return out
}

func matchSegment(pattern, value string) bool {
	pattern = collapseRunes(pattern, '*')
	for len(pattern) > 0 {
		switch pattern[0] {
		case '*':
			pattern = pattern[1:]
			if len(pattern) == 0 {
				return true
			}
			for i := 0; i <= len(value); i++ {
				if matchSegment(pattern, value[i:]) {
					return true
				}
			}
			return false
		case '?':
			if len(value) == 0 {
				return false
			}
			pattern = pattern[1:]
			value = value[1:]
		default:
			if len(value) == 0 || pattern[0] != value[0] {
				return false
			}
			pattern = pattern[1:]
			value = value[1:]
		}
	}
	return len(value) == 0
}

func collapseRunes(value string, target byte) string {
	var b strings.Builder
	last := byte(0)
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == target && last == target {
			continue
		}
		b.WriteByte(c)
		last = c
	}
	return b.String()
}
