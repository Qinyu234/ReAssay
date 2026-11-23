package configuration

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrNotFound = errors.New("configuration: not found")
	ErrConflict = errors.New("configuration: revision conflict")
	ErrInvalid  = errors.New("configuration: invalid configuration")
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("configuration: invalid %s: %s", e.Field, e.Reason)
}

func (e *ValidationError) Unwrap() error {
	return ErrInvalid
}

type Configuration struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	LatestRevision int64  `json:"latestRevision"`
	CreatedAt      int64  `json:"createdAt"`
	UpdatedAt      int64  `json:"updatedAt"`
}

type Revision struct {
	Revision     int64       `json:"revision"`
	CreatedAt    int64       `json:"createdAt"`
	Provider     string      `json:"provider"`
	Model        string      `json:"model"`
	Persona      string      `json:"persona"`
	Instructions []string    `json:"instructions"`
	Components   []Component `json:"components"`
	Budget       Budget      `json:"budget"`
	Params       Params      `json:"params"`
}

type Component struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version"`
}

type Budget struct {
	ContextTokens int64 `json:"contextTokens"`
	MaxSteps      int64 `json:"maxSteps"`
	Concurrency   int64 `json:"concurrency"`
}

type Params struct {
	Temperature float64 `json:"temperature"`
	MaxOutput   int64   `json:"maxOutput"`
	Thinking    string  `json:"thinking"`
}

type RevisionMeta struct {
	Revision  int64 `json:"revision"`
	CreatedAt int64 `json:"createdAt"`
}

const digestVersion = 1

func Digest(content Revision) (string, error) {
	normalizeRevision(&content)
	var b bytes.Buffer
	writeDigestString(&b, "reassay.configuration.digest")
	writeDigestInt64(&b, digestVersion)
	writeDigestString(&b, content.Provider)
	writeDigestString(&b, content.Model)
	writeDigestString(&b, content.Persona)
	writeDigestInt64(&b, int64(len(content.Instructions)))
	for _, instruction := range content.Instructions {
		writeDigestString(&b, instruction)
	}
	writeDigestInt64(&b, int64(len(content.Components)))
	for _, component := range content.Components {
		writeDigestString(&b, component.Kind)
		writeDigestString(&b, component.ID)
		writeDigestString(&b, component.Version)
	}
	writeDigestInt64(&b, content.Budget.ContextTokens)
	writeDigestInt64(&b, content.Budget.MaxSteps)
	writeDigestInt64(&b, content.Budget.Concurrency)
	writeDigestFloat64(&b, content.Params.Temperature)
	writeDigestInt64(&b, content.Params.MaxOutput)
	writeDigestString(&b, content.Params.Thinking)
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:]), nil
}

type Store struct {
	path           string
	mu             sync.RWMutex
	configurations map[string]*configurationRecord
}

type configurationRecord struct {
	Configuration
	Revisions []Revision `json:"revisions"`
}

type storeFile struct {
	Configurations []configurationRecord `json:"configurations"`
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, &ValidationError{Field: "path", Reason: "must not be empty"}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("configuration: create directory: %w", err)
	}
	s := &Store{path: path, configurations: make(map[string]*configurationRecord)}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("configuration: read store: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	configurations, err := parseStore(raw)
	if err != nil {
		return nil, err
	}
	s.configurations = configurations
	return s, nil
}

func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		s.configurations = make(map[string]*configurationRecord)
		return nil
	}
	if err != nil {
		return fmt.Errorf("configuration: read store: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		s.configurations = make(map[string]*configurationRecord)
		return nil
	}
	configurations, err := parseStore(raw)
	if err != nil {
		return err
	}
	s.configurations = configurations
	return nil
}

func parseStore(raw []byte) (map[string]*configurationRecord, error) {
	configurations := make(map[string]*configurationRecord)
	if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, fmt.Errorf("configuration: corrupt store: expected object")
	}
	var file storeFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("configuration: corrupt store: %w", err)
	}
	for _, loaded := range file.Configurations {
		if loaded.ID == "" {
			return nil, fmt.Errorf("configuration: corrupt store: empty configuration id")
		}
		if _, exists := configurations[loaded.ID]; exists {
			return nil, fmt.Errorf("configuration: corrupt store: duplicate configuration id %s", loaded.ID)
		}
		if err := validateName(loaded.Name); err != nil {
			return nil, fmt.Errorf("configuration: corrupt store: %w", err)
		}
		if loaded.LatestRevision <= 0 || int64(len(loaded.Revisions)) != loaded.LatestRevision {
			return nil, fmt.Errorf("configuration: corrupt store: revision count mismatch for %s", loaded.ID)
		}
		revisions := make([]Revision, len(loaded.Revisions))
		for i, revision := range loaded.Revisions {
			if revision.Revision != int64(i+1) {
				return nil, fmt.Errorf("configuration: corrupt store: invalid revision sequence for %s", loaded.ID)
			}
			normalizeRevision(&revision)
			if err := validateRevision(&revision); err != nil {
				return nil, fmt.Errorf("configuration: corrupt store: %w", err)
			}
			revisions[i] = revision
		}
		record := &configurationRecord{Configuration: loaded.Configuration, Revisions: revisions}
		configurations[loaded.ID] = record
	}
	return configurations, nil
}

func (s *Store) List() ([]Configuration, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Configuration, 0, len(s.configurations))
	for _, record := range s.configurations {
		out = append(out, record.Configuration)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *Store) Get(id string) (Configuration, Revision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return Configuration{}, Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return record.Configuration, cloneRevision(record.Revisions[len(record.Revisions)-1]), nil
}

func (s *Store) Revisions(id string) ([]RevisionMeta, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	out := make([]RevisionMeta, 0, len(record.Revisions))
	for i := len(record.Revisions) - 1; i >= 0; i-- {
		out = append(out, RevisionMeta{
			Revision:  record.Revisions[i].Revision,
			CreatedAt: record.Revisions[i].CreatedAt,
		})
	}
	return out, nil
}

func (s *Store) Revision(id string, revision int64) (Revision, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.configurations[id]
	if !ok {
		return Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	for _, item := range record.Revisions {
		if item.Revision == revision {
			return cloneRevision(item), nil
		}
	}
	return Revision{}, fmt.Errorf("%w: revision %d for %s", ErrNotFound, revision, id)
}

func (s *Store) Create(name string, content Revision) (Configuration, Revision, error) {
	if err := validateName(name); err != nil {
		return Configuration{}, Revision{}, err
	}
	normalizeRevision(&content)
	if err := validateRevision(&content); err != nil {
		return Configuration{}, Revision{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.newIDLocked()
	if err != nil {
		return Configuration{}, Revision{}, err
	}
	now := time.Now().UnixMilli()
	content.Revision = 1
	content.CreatedAt = now
	record := &configurationRecord{
		Configuration: Configuration{
			ID:             id,
			Name:           name,
			LatestRevision: 1,
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		Revisions: []Revision{cloneRevision(content)},
	}
	s.configurations[id] = record
	if err := s.persistLocked(); err != nil {
		delete(s.configurations, id)
		return Configuration{}, Revision{}, err
	}
	return record.Configuration, cloneRevision(record.Revisions[0]), nil
}

func (s *Store) Publish(id string, expectedRevision int64, name string, content Revision) (Configuration, Revision, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.configurations[id]
	if !ok {
		return Configuration{}, Revision{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if current.LatestRevision != expectedRevision {
		return Configuration{}, Revision{}, fmt.Errorf(
			"%w: %s has revision %d, expected %d",
			ErrConflict, id, current.LatestRevision, expectedRevision,
		)
	}
	if err := validateName(name); err != nil {
		return Configuration{}, Revision{}, err
	}
	normalizeRevision(&content)
	if err := validateRevision(&content); err != nil {
		return Configuration{}, Revision{}, err
	}
	now := time.Now().UnixMilli()
	nextRevision := current.LatestRevision + 1
	content.Revision = nextRevision
	content.CreatedAt = now
	next := &configurationRecord{
		Configuration: Configuration{
			ID:             current.ID,
			Name:           name,
			LatestRevision: nextRevision,
			CreatedAt:      current.CreatedAt,
			UpdatedAt:      now,
		},
		Revisions: make([]Revision, 0, len(current.Revisions)+1),
	}
	for _, revision := range current.Revisions {
		next.Revisions = append(next.Revisions, cloneRevision(revision))
	}
	next.Revisions = append(next.Revisions, cloneRevision(content))
	s.configurations[id] = next
	if err := s.persistLocked(); err != nil {
		s.configurations[id] = current
		return Configuration{}, Revision{}, err
	}
	return next.Configuration, cloneRevision(next.Revisions[len(next.Revisions)-1]), nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}

func (s *Store) newIDLocked() (string, error) {
	for {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", fmt.Errorf("configuration: generate id: %w", err)
		}
		id := "configuration_" + hex.EncodeToString(raw[:])
		if _, exists := s.configurations[id]; !exists {
			return id, nil
		}
	}
}

func (s *Store) persistLocked() error {
	records := make([]configurationRecord, 0, len(s.configurations))
	for _, record := range s.configurations {
		cloned := configurationRecord{
			Configuration: record.Configuration,
			Revisions:     make([]Revision, len(record.Revisions)),
		}
		for i, revision := range record.Revisions {
			cloned.Revisions[i] = cloneRevision(revision)
		}
		records = append(records, cloned)
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt != records[j].CreatedAt {
			return records[i].CreatedAt < records[j].CreatedAt
		}
		return records[i].ID < records[j].ID
	})
	data, err := json.MarshalIndent(storeFile{Configurations: records}, "", "  ")
	if err != nil {
		return fmt.Errorf("configuration: encode store: %w", err)
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".configurations-*.tmp")
	if err != nil {
		return fmt.Errorf("configuration: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("configuration: set temp file mode: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("configuration: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("configuration: sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("configuration: close temp file: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("configuration: replace store: %w", err)
	}
	return nil
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	if utf8.RuneCountInString(name) > 80 {
		return &ValidationError{Field: "name", Reason: "must be at most 80 characters"}
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return &ValidationError{Field: "name", Reason: "must not contain control characters"}
		}
	}
	return nil
}

func validateRevision(content *Revision) error {
	if err := validateOptionalText("provider", content.Provider); err != nil {
		return err
	}
	if err := validateOptionalText("model", content.Model); err != nil {
		return err
	}
	if err := validateOptionalText("persona", content.Persona); err != nil {
		return err
	}
	if len(content.Instructions) > 100 {
		return &ValidationError{Field: "instructions", Reason: "must contain at most 100 entries"}
	}
	for i, instruction := range content.Instructions {
		field := fmt.Sprintf("instructions[%d]", i)
		if strings.TrimSpace(instruction) == "" {
			return &ValidationError{Field: field, Reason: "must not be empty"}
		}
		if utf8.RuneCountInString(instruction) > 200 {
			return &ValidationError{Field: field, Reason: "must be at most 200 characters"}
		}
	}
	for i, component := range content.Components {
		field := fmt.Sprintf("components[%d]", i)
		switch component.Kind {
		case "mcp", "skill", "tool", "persona":
		default:
			return &ValidationError{Field: field + ".kind", Reason: fmt.Sprintf("unknown kind %q", component.Kind)}
		}
		if strings.TrimSpace(component.ID) == "" {
			return &ValidationError{Field: field + ".id", Reason: "must not be empty"}
		}
		if utf8.RuneCountInString(component.ID) > 200 {
			return &ValidationError{Field: field + ".id", Reason: "must be at most 200 characters"}
		}
	}
	if content.Budget.ContextTokens < 0 {
		return &ValidationError{Field: "budget.contextTokens", Reason: "must not be negative"}
	}
	if content.Budget.MaxSteps < 0 || content.Budget.MaxSteps > 10000 {
		return &ValidationError{Field: "budget.maxSteps", Reason: "must be between 0 and 10000"}
	}
	if content.Budget.Concurrency < 0 || content.Budget.Concurrency > 10000 {
		return &ValidationError{Field: "budget.concurrency", Reason: "must be between 0 and 10000"}
	}
	if math.IsNaN(content.Params.Temperature) || math.IsInf(content.Params.Temperature, 0) ||
		content.Params.Temperature < 0 || content.Params.Temperature > 2 {
		return &ValidationError{Field: "params.temperature", Reason: "must be between 0 and 2"}
	}
	if content.Params.MaxOutput < 0 {
		return &ValidationError{Field: "params.maxOutput", Reason: "must not be negative"}
	}
	switch content.Params.Thinking {
	case "", "low", "medium", "high":
	default:
		return &ValidationError{Field: "params.thinking", Reason: fmt.Sprintf("unknown value %q", content.Params.Thinking)}
	}
	return nil
}

func validateOptionalText(field, value string) error {
	if utf8.RuneCountInString(value) > 200 {
		return &ValidationError{Field: field, Reason: "must be at most 200 characters"}
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return &ValidationError{Field: field, Reason: "must not contain control characters"}
		}
	}
	return nil
}

func normalizeRevision(content *Revision) {
	instructions := make([]string, len(content.Instructions))
	copy(instructions, content.Instructions)
	components := make([]Component, len(content.Components))
	copy(components, content.Components)
	content.Instructions = instructions
	content.Components = components
}

func cloneRevision(content Revision) Revision {
	content.Instructions = append([]string{}, content.Instructions...)
	content.Components = append([]Component{}, content.Components...)
	return content
}

func writeDigestBytes(b *bytes.Buffer, value []byte) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	b.Write(size[:])
	b.Write(value)
}

func writeDigestString(b *bytes.Buffer, value string) {
	writeDigestBytes(b, []byte(value))
}

func writeDigestInt64(b *bytes.Buffer, value int64) {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], uint64(value))
	b.Write(raw[:])
}

func writeDigestFloat64(b *bytes.Buffer, value float64) {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], math.Float64bits(value))
	b.Write(raw[:])
}
