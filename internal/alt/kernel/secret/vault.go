package secret

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
)

const (
	vaultName     = "secrets.enc"
	keyName       = "vault.key"
	lockName      = "vault.lock"
	magic         = "REASSAY-VAULT-1\n"
	maxVaultBytes = 16 << 20
)

type Vault struct {
	mu       sync.Mutex
	dir      string
	path     string
	keyPath  string
	lockPath string
	aead     cipher.AEAD
	secrets  map[string]storedSecret
	clock    *clock.Clock
	closed   bool
}

func OpenVault(dataDir string) (*Vault, error) {
	directory, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, ErrInvalidInput
	}
	if filepath.Base(directory) != ".reassay" {
		directory = filepath.Join(directory, ".reassay")
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, errors.New("secret: vault directory unavailable")
	}
	if err := journal.SecurePath(directory, true); err != nil {
		return nil, errors.New("secret: vault directory permissions failed")
	}
	lockPath := filepath.Join(directory, lockName)
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, errors.New("secret: vault is in use")
		}
		return nil, errors.New("secret: vault ownership failed")
	}
	if err := journal.SecurePath(lockPath, false); err != nil {
		_ = lock.Close()
		_ = os.Remove(lockPath)
		return nil, errors.New("secret: vault ownership permissions failed")
	}
	if err := lock.Close(); err != nil {
		_ = os.Remove(lockPath)
		return nil, errors.New("secret: vault ownership failed")
	}
	vault := &Vault{dir: directory, path: filepath.Join(directory, vaultName), keyPath: filepath.Join(directory, keyName), lockPath: lockPath, secrets: make(map[string]storedSecret)}
	node, err := id.New("node")
	if err != nil {
		_ = os.Remove(lockPath)
		return nil, err
	}
	vault.clock, err = clock.New(node)
	if err != nil {
		_ = os.Remove(lockPath)
		return nil, err
	}
	vault.aead, err = loadCipher(vault.keyPath)
	if err != nil {
		_ = os.Remove(lockPath)
		return nil, errors.New("secret: vault key unavailable")
	}
	if err := vault.load(); err != nil {
		_ = os.Remove(lockPath)
		return nil, err
	}
	return vault, nil
}

func (v *Vault) Put(ctx context.Context, caller access.Caller, name, providerType string, allowedHosts []string, values map[string]string) (SecretMeta, error) {
	if err := ctx.Err(); err != nil {
		return SecretMeta{}, err
	}
	if !caller.Admin {
		return SecretMeta{}, ErrForbidden
	}
	cleanName, cleanType, cleanHosts, cleanValues, err := validatePut(name, providerType, allowedHosts, values)
	if err != nil {
		return SecretMeta{}, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return SecretMeta{}, errors.New("secret: vault closed")
	}
	previous := v.secrets[cleanName]
	secretID := previous.Meta.ID
	if secretID == "" {
		secretID, err = id.New("sec")
		if err != nil {
			return SecretMeta{}, err
		}
	}
	keys := make([]string, 0, len(cleanValues))
	for key := range cleanValues {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	meta := SecretMeta{ID: secretID, Name: cleanName, ProviderType: cleanType, Keys: keys, AllowedHosts: cleanHosts, UpdatedAt: v.clock.Now(), Fingerprint: fingerprint(cleanName, cleanValues)}
	record := storedSecret{Meta: meta, Values: cleanValues}
	next := cloneSecrets(v.secrets)
	next[cleanName] = record
	if err := v.save(next); err != nil {
		return SecretMeta{}, err
	}
	v.secrets = next
	return cloneMeta(meta), nil
}

func (v *Vault) List(ctx context.Context, caller access.Caller) ([]SecretMeta, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !caller.Admin && access.Evaluate(caller, "secret", "*", access.VerbSecretRead, "") != nil {
		return nil, ErrForbidden
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return nil, errors.New("secret: vault closed")
	}
	names := make([]string, 0, len(v.secrets))
	for name := range v.secrets {
		names = append(names, name)
	}
	sort.Strings(names)
	items := make([]SecretMeta, 0, len(names))
	for _, name := range names {
		items = append(items, cloneMeta(v.secrets[name].Meta))
	}
	return items, nil
}

func (v *Vault) Delete(ctx context.Context, caller access.Caller, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !caller.Admin {
		return ErrForbidden
	}
	if !validName(name) {
		return ErrInvalidInput
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("secret: vault closed")
	}
	if _, exists := v.secrets[name]; !exists {
		return ErrNotFound
	}
	next := cloneSecrets(v.secrets)
	delete(next, name)
	if err := v.save(next); err != nil {
		return err
	}
	v.secrets = next
	return nil
}

func (v *Vault) ValidateRef(ctx context.Context, caller access.Caller, ref SecretRef, targetURL string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ref.Validate(); err != nil {
		return err
	}
	if access.Evaluate(caller, "secret", ref.Name, access.VerbUseSecret, "") != nil {
		return ErrForbidden
	}
	host, err := targetHost(targetURL)
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return errors.New("secret: vault closed")
	}
	record, exists := v.secrets[ref.Name]
	if !exists {
		return ErrNotFound
	}
	if !hostAllowed(host, record.Meta.AllowedHosts) {
		return ErrHostMismatch
	}
	if _, exists := record.Values[ref.Key]; !exists {
		return ErrNotFound
	}
	return nil
}

func (v *Vault) ResolveForEgress(ctx context.Context, caller access.Caller, ref SecretRef, targetURL string) (string, error) {
	if err := v.ValidateRef(ctx, caller, ref, targetURL); err != nil {
		return "", err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return "", errors.New("secret: vault closed")
	}
	value := v.secrets[ref.Name].Values[ref.Key]
	if value == "" {
		return "", ErrNotFound
	}
	return value, nil
}

func (v *Vault) Close() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.closed {
		return nil
	}
	v.closed = true
	for name := range v.secrets {
		clear(v.secrets[name].Values)
	}
	v.secrets = nil
	if err := os.Remove(v.lockPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.New("secret: vault close failed")
	}
	return nil
}

func validatePut(name, providerType string, hosts []string, values map[string]string) (string, string, []string, map[string]string, error) {
	if !validName(name) {
		return "", "", nil, nil, ErrInvalidInput
	}
	if providerType != "openai" && providerType != "anthropic" && providerType != "custom" {
		return "", "", nil, nil, ErrInvalidInput
	}
	if len(hosts) == 0 || len(hosts) > 32 {
		return "", "", nil, nil, ErrInvalidInput
	}
	cleanHosts := make([]string, 0, len(hosts))
	seenHosts := make(map[string]struct{})
	for _, host := range hosts {
		normalized, err := normalizeHostPattern(host)
		if err != nil {
			return "", "", nil, nil, err
		}
		if _, exists := seenHosts[normalized]; exists {
			continue
		}
		seenHosts[normalized] = struct{}{}
		cleanHosts = append(cleanHosts, normalized)
	}
	if len(values) == 0 || len(values) > 64 {
		return "", "", nil, nil, ErrInvalidInput
	}
	cleanValues := make(map[string]string, len(values))
	total := 0
	for key, value := range values {
		if !validKey(key) || value == "" || len(value) > 64<<10 {
			return "", "", nil, nil, ErrInvalidInput
		}
		total += len(value)
		cleanValues[key] = value
	}
	if total > 1<<20 {
		return "", "", nil, nil, ErrInvalidInput
	}
	return name, providerType, cleanHosts, cleanValues, nil
}

func normalizeHostPattern(pattern string) (string, error) {
	if len(pattern) == 0 || len(pattern) > 253 || strings.ContainsAny(pattern, "/\\?#@\x00\r\n :") {
		return "", ErrInvalidInput
	}
	pattern = strings.ToLower(strings.TrimSuffix(pattern, "."))
	if strings.HasPrefix(pattern, "*.") {
		pattern = pattern[2:]
		if pattern == "" || strings.Contains(pattern, "*") {
			return "", ErrInvalidInput
		}
		return "*." + pattern, nil
	}
	if strings.Contains(pattern, "*") {
		return "", ErrInvalidInput
	}
	return pattern, nil
}

func targetHost(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return "", ErrInvalidInput
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && !(scheme == "http" && isLoopback(parsed.Hostname())) {
		return "", ErrInvalidInput
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "" {
		return "", ErrInvalidInput
	}
	return host, nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	if index := strings.LastIndex(host, "%"); index >= 0 {
		host = host[:index]
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func hostAllowed(host string, patterns []string) bool {
	for _, pattern := range patterns {
		if strings.HasPrefix(pattern, "*.") {
			suffix := pattern[1:]
			if len(host) > len(suffix) && strings.HasSuffix(host, suffix) {
				return true
			}
		} else if host == pattern {
			return true
		}
	}
	return false
}

func loadCipher(path string) (cipher.AEAD, error) {
	key, err := loadKey(path)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func (v *Vault) load() error {
	info, err := os.Lstat(v.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("secret: encrypted vault is invalid")
	}
	data, err := os.ReadFile(v.path)
	if err != nil || len(data) > maxVaultBytes || !strings.HasPrefix(string(data), magic) {
		return errors.New("secret: encrypted vault is invalid")
	}
	sealed := []byte(data[len(magic):])
	if len(sealed) < v.aead.NonceSize() {
		return errors.New("secret: encrypted vault is invalid")
	}
	nonce := sealed[:v.aead.NonceSize()]
	plaintext, err := v.aead.Open(nil, nonce, sealed[v.aead.NonceSize():], []byte(magic))
	if err != nil {
		return errors.New("secret: encrypted vault cannot be authenticated")
	}
	var file vaultFile
	if err := json.Unmarshal(plaintext, &file); err != nil || file.Version != 1 {
		return errors.New("secret: encrypted vault schema is invalid")
	}
	secrets := make(map[string]storedSecret, len(file.Secrets))
	for _, record := range file.Secrets {
		if !validName(record.Meta.Name) || len(record.Values) == 0 {
			return errors.New("secret: encrypted vault record is invalid")
		}
		if _, exists := secrets[record.Meta.Name]; exists {
			return errors.New("secret: encrypted vault record is duplicated")
		}
		secrets[record.Meta.Name] = record
	}
	v.secrets = secrets
	return nil
}

func (v *Vault) save(secrets map[string]storedSecret) error {
	names := make([]string, 0, len(secrets))
	for name := range secrets {
		names = append(names, name)
	}
	sort.Strings(names)
	file := vaultFile{Version: 1, Secrets: make([]storedSecret, 0, len(names))}
	for _, name := range names {
		file.Secrets = append(file.Secrets, secrets[name])
	}
	plaintext, err := json.Marshal(file)
	if err != nil || len(plaintext) > maxVaultBytes {
		return errors.New("secret: vault is too large")
	}
	nonce := make([]byte, v.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return errors.New("secret: encryption randomness unavailable")
	}
	sealed := v.aead.Seal(nonce, nonce, plaintext, []byte(magic))
	data := append([]byte(magic), sealed...)
	temporaryFile, err := os.CreateTemp(v.dir, "secrets-*.tmp")
	if err != nil {
		return errors.New("secret: vault write failed")
	}
	temporary := temporaryFile.Name()
	if _, err := temporaryFile.Write(data); err != nil {
		_ = temporaryFile.Close()
		_ = os.Remove(temporary)
		return errors.New("secret: vault write failed")
	}
	if err := journal.SecurePath(temporary, false); err != nil {
		_ = temporaryFile.Close()
		_ = os.Remove(temporary)
		return errors.New("secret: vault permissions failed")
	}
	if err := temporaryFile.Sync(); err != nil {
		_ = temporaryFile.Close()
		_ = os.Remove(temporary)
		return errors.New("secret: vault sync failed")
	}
	if err := temporaryFile.Close(); err != nil {
		_ = os.Remove(temporary)
		return errors.New("secret: vault close failed")
	}
	if err := os.Rename(temporary, v.path); err != nil {
		_ = os.Remove(temporary)
		return errors.New("secret: vault replacement failed")
	}
	return journal.SecurePath(v.path, false)
}

func cloneSecrets(source map[string]storedSecret) map[string]storedSecret {
	next := make(map[string]storedSecret, len(source))
	for name, record := range source {
		values := make(map[string]string, len(record.Values))
		for key, value := range record.Values {
			values[key] = value
		}
		record.Meta.Keys = append([]string(nil), record.Meta.Keys...)
		record.Meta.AllowedHosts = append([]string(nil), record.Meta.AllowedHosts...)
		record.Values = values
		next[name] = record
	}
	return next
}

func cloneMeta(meta SecretMeta) SecretMeta {
	meta.Keys = append([]string(nil), meta.Keys...)
	meta.AllowedHosts = append([]string(nil), meta.AllowedHosts...)
	return meta
}

func fingerprint(name string, values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	hash := sha256.New()
	_, _ = hash.Write([]byte(name))
	for _, key := range keys {
		_, _ = hash.Write([]byte("\x00" + key + "\x00" + values[key]))
	}
	return hex.EncodeToString(hash.Sum(nil))
}
